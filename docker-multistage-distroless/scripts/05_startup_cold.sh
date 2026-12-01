#!/usr/bin/env bash
# COLD START : pull depuis un registre local (registry:2) + run jusqu'à /health OK.
# Le débit est limité avec `tc` (Linux) pour simuler un vrai réseau.
#   THROTTLE=50mbit  (défaut)   |  THROTTLE="" pour désactiver
#   RUNS=3 (défaut)             |  REGISTRY_PORT=5000
source "$(dirname "$0")/lib.sh"

RUNS="${RUNS:-3}"
THROTTLE="${THROTTLE-50mbit}"
REGISTRY_PORT="${REGISTRY_PORT:-5000}"
REGISTRY="localhost:${REGISTRY_PORT}"
THROTTLE_ACTIVE=0

throttle_on() {
  [[ -z "$THROTTLE" ]] && return 0
  if [[ "$(uname -s)" != "Linux" ]] || ! command -v tc >/dev/null 2>&1; then
    warn "tc indisponible : pas de limitation de débit (le rapport calculera un temps de pull THÉORIQUE)."
    THROTTLE=""; return 0
  fi
  log "Limitation du débit du registre à $THROTTLE (tc sur lo, port source $REGISTRY_PORT) — sudo requis"
  sudo tc qdisc replace dev lo root handle 1: prio
  sudo tc qdisc replace dev lo parent 1:3 handle 30: tbf rate "$THROTTLE" burst 512kb latency 500ms
  sudo tc filter add dev lo protocol ip parent 1: prio 3 u32 match ip sport "$REGISTRY_PORT" 0xffff flowid 1:3
  THROTTLE_ACTIVE=1
}
throttle_off() {
  (( THROTTLE_ACTIVE == 1 )) && sudo tc qdisc del dev lo root 2>/dev/null || true
  THROTTLE_ACTIVE=0
}
cleanup() { throttle_off; [[ -z "${KEEP_REGISTRY:-}" ]] && docker rm -f poc-registry >/dev/null 2>&1 || true; }
trap cleanup EXIT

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

out="$RESULTS/startup_cold.csv"
echo "variant,run,pull_ms,start_ms,total_ms" > "$out"

throttle_on
for i in $(seq 1 "$RUNS"); do
  for v in "${VARIANTS[@]}"; do
    # Retire l'image (toutes ses étiquettes) pour forcer un vrai téléchargement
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
throttle_off

# Restaure les étiquettes locales pour pouvoir relancer les autres scripts
for v in "${VARIANTS[@]}"; do
  docker pull -q "${REGISTRY}/${IMAGE_NAME}:${v}" >/dev/null 2>&1 || true
  docker tag "${REGISTRY}/${IMAGE_NAME}:${v}" "${IMAGE_NAME}:${v}" 2>/dev/null || true
done
echo "$THROTTLE" > "$RESULTS/throttle.txt"
log "Résultats -> results/startup_cold.csv"
