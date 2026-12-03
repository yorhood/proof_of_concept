#!/usr/bin/env bash
# COLD START : pull depuis un registre local (registry:2) + run jusqu'à /health OK.
#
# Pour que la mesure soit VRAIMENT à froid :
#   1. le débit est limité DANS le conteneur du registre (tc tbf sur eth0) : pas de sudo,
#      fonctionne sous Linux, WSL2 et Docker Desktop ;
#   2. les images de base (golang, alpine, distroless) et le cache de build sont PURGÉS avant
#      les pulls. Sinon seules les dernières couches sont téléchargées (les couches de base
#      sont déjà locales) et la taille de l'image ne se voit plus dans le temps de pull.
#
#   THROTTLE_MBIT=50 (défaut) | 0 pour désactiver      RUNS=3 | REGISTRY_PORT=5000
#   BASE_IMAGES="golang alpine gcr.io/distroless/static-debian12"   (dépôts purgés)
source "$(dirname "$0")/lib.sh"

RUNS="${RUNS:-3}"
THROTTLE_MBIT="${THROTTLE_MBIT:-50}"
REGISTRY_PORT="${REGISTRY_PORT:-5000}"
REGISTRY="localhost:${REGISTRY_PORT}"
BASE_IMAGES="${BASE_IMAGES:-golang alpine gcr.io/distroless/static-debian12}"
TC_IMAGE="${TC_IMAGE:-alpine:3.20}"

cleanup() { [[ -z "${KEEP_REGISTRY:-}" ]] && docker rm -f poc-registry >/dev/null 2>&1 || true; }
trap cleanup EXIT

# Exécute `tc <args>` dans l'espace réseau du registre (conteneur jetable avec NET_ADMIN)
tc_registry() {
  docker run --rm --network container:poc-registry --cap-add NET_ADMIN "$TC_IMAGE" \
    sh -c "apk add -q --no-cache iproute2-tc >/dev/null 2>&1 && tc $*"
}

# Taille compressée réelle = somme des blobs du manifeste dans le registre
manifest_size() {
  local repo="$1" tag="$2" m d
  local acc='application/vnd.oci.image.index.v1+json, application/vnd.docker.distribution.manifest.list.v2+json, application/vnd.oci.image.manifest.v1+json, application/vnd.docker.distribution.manifest.v2+json'
  m=$(curl -s -H "Accept: $acc" "http://${REGISTRY}/v2/${repo}/manifests/${tag}")
  if jq -e '.manifests' >/dev/null 2>&1 <<<"$m"; then
    d=$(jq -r '[.manifests[] | select(.platform.architecture != "unknown")][0].digest' <<<"$m")
    m=$(curl -s -H "Accept: $acc" "http://${REGISTRY}/v2/${repo}/manifests/${d}")
  fi
  jq '[.config.size, (.layers[].size)] | add' <<<"$m"
}

# Supprime images du PoC, images de base et cache de build (pulls réellement à froid)
purge_local() {
  local v b
  for v in "${VARIANTS[@]}"; do
    docker rmi -f "${REGISTRY}/${IMAGE_NAME}:${v}" "${IMAGE_NAME}:${v}" >/dev/null 2>&1 || true
  done
  # shellcheck disable=SC2086
  for b in $BASE_IMAGES; do
    docker images -q "$b" | sort -u | xargs -r docker rmi -f >/dev/null 2>&1 || true
  done
  docker builder prune -af >/dev/null 2>&1 || true
}

# Débit moyen effectif du plus gros variant : détecte un throttling inactif ou un cache
check_effective() {
  local eff
  eff=$(awk -F, '
    FNR == 1 { next }
    FILENAME ~ /compressed_registry/ { c[$1] = $2 + 0; next }
    { n[$1]++; p[$1, n[$1]] = $3 + 0 }
    END {
      best = 0; for (v in c) if (c[v] > best) { best = c[v]; bv = v }
      m = n[bv]; if (m == 0) exit
      for (i = 1; i <= m; i++) a[i] = p[bv, i]
      for (i = 2; i <= m; i++) { t = a[i]; j = i - 1; while (j >= 1 && a[j] > t) { a[j+1] = a[j]; j-- }; a[j+1] = t }
      med = (m % 2) ? a[(m + 1) / 2] : (a[m / 2] + a[m / 2 + 1]) / 2
      if (med > 0) printf "%.0f", best * 8 / (med / 1000) / 1e6
    }' "$RESULTS/compressed_registry.csv" "$RESULTS/startup_cold.csv")
  if (( THROTTLE_MBIT <= 0 )); then
    echo "aucune limitation (débit non contrôlé)" > "$RESULTS/throttle.txt"
  elif [[ -z "$eff" ]]; then
    echo "${THROTTLE_MBIT} Mbit/s demandés (débit effectif inconnu)" > "$RESULTS/throttle.txt"
  elif (( eff > THROTTLE_MBIT * 3 / 2 )); then
    warn "Débit effectif ≈ ${eff} Mbit/s pour une consigne de ${THROTTLE_MBIT} : throttling inefficace OU couches en cache."
    warn "NE PAS PUBLIER ces valeurs cold. Voir README > Dépannage."
    echo "NON EFFECTIF (≈ ${eff} Mbit/s mesurés pour ${THROTTLE_MBIT} demandés)" > "$RESULTS/throttle.txt"
  else
    log "Débit effectif ≈ ${eff} Mbit/s (consigne ${THROTTLE_MBIT}) : mesure cohérente."
    echo "${THROTTLE_MBIT} Mbit/s (effectif ≈ ${eff} Mbit/s)" > "$RESULTS/throttle.txt"
  fi
}

log "Démarrage du registre local sur $REGISTRY"
docker rm -f poc-registry >/dev/null 2>&1 || true
docker run -d --name poc-registry -p "127.0.0.1:${REGISTRY_PORT}:5000" registry:2 >/dev/null
until curl -sf "http://${REGISTRY}/v2/" >/dev/null; do sleep 0.2; done

echo "variant,compressed_registry_bytes" > "$RESULTS/compressed_registry.csv"
for v in "${VARIANTS[@]}"; do
  docker tag "${IMAGE_NAME}:${v}" "${REGISTRY}/${IMAGE_NAME}:${v}"
  docker push -q "${REGISTRY}/${IMAGE_NAME}:${v}" >/dev/null
  echo "$v,$(manifest_size "$IMAGE_NAME" "$v")" >> "$RESULTS/compressed_registry.csv"
done

if (( THROTTLE_MBIT > 0 )); then
  log "Limitation du débit du registre à ${THROTTLE_MBIT} Mbit/s (tc tbf dans le conteneur du registre)"
  tc_registry "qdisc replace dev eth0 root tbf rate ${THROTTLE_MBIT}mbit burst 256kb latency 400ms" \
    || { warn "Throttling impossible (réseau pour apk ? noyau sans sch_tbf ?) : mesure NON limitée."; THROTTLE_MBIT=0; }
fi

log "Purge des images locales, des images de base et du cache de build (pour un vrai cold start)"
purge_local

out="$RESULTS/startup_cold.csv"
echo "variant,run,pull_ms,start_ms,total_ms" > "$out"
for i in $(seq 1 "$RUNS"); do
  for v in "${VARIANTS[@]}"; do
    docker rm -f "poc-cold-$v" >/dev/null 2>&1 || true
    docker rmi -f "${REGISTRY}/${IMAGE_NAME}:${v}" "${IMAGE_NAME}:${v}" >/dev/null 2>&1 || true
    t0=$(now_ms)
    docker pull -q "${REGISTRY}/${IMAGE_NAME}:${v}" >/dev/null
    t1=$(now_ms)
    start=$(start_and_wait "poc-cold-$v" "${REGISTRY}/${IMAGE_NAME}:${v}")
    echo "$v,$i,$(( t1 - t0 )),$start,$(( t1 - t0 + start ))" >> "$out"
    log "run $i/$RUNS  $v  pull=$(( t1 - t0 )) ms  start=${start} ms"
  done
done

check_effective

# Débridage puis restauration des étiquettes locales (les images de base seront re-téléchargées au prochain build)
(( THROTTLE_MBIT > 0 )) && tc_registry "qdisc del dev eth0 root" >/dev/null 2>&1 || true
for v in "${VARIANTS[@]}"; do
  docker pull -q "${REGISTRY}/${IMAGE_NAME}:${v}" >/dev/null 2>&1 || true
  docker tag "${REGISTRY}/${IMAGE_NAME}:${v}" "${IMAGE_NAME}:${v}" 2>/dev/null || true
done
log "Résultats -> results/startup_cold.csv  (débit : $(cat "$RESULTS/throttle.txt"))"
