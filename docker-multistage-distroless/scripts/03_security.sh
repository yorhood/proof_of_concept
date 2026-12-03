#!/usr/bin/env bash
# Surface d'attaque : CVE (Trivy, Grype), paquets (Syft), contenu du FS,
# présence de shell / gestionnaire de paquets / outils réseau, utilisateur.
source "$(dirname "$0")/lib.sh"

out="$RESULTS/security.csv"
echo "variant,trivy_critical,trivy_high,trivy_medium,trivy_low,trivy_total,grype_total,syft_packages,fs_files,fs_executables,has_shell,has_pkg_manager,has_net_tools,default_user" > "$out"

for v in "${VARIANTS[@]}"; do
  img="${IMAGE_NAME}:${v}"
  log "Analyse $v"

  trivy image --quiet --format json --output "$RESULTS/trivy_${v}.json" "$img"
  cnt() { jq "[.Results[]?.Vulnerabilities[]? | select(.Severity==\"$1\")] | length" "$RESULTS/trivy_${v}.json"; }
  tc=$(cnt CRITICAL); th=$(cnt HIGH); tm=$(cnt MEDIUM); tl=$(cnt LOW)
  tt=$(jq '[.Results[]?.Vulnerabilities[]?] | length' "$RESULTS/trivy_${v}.json")

  grype -q "$img" -o json > "$RESULTS/grype_${v}.json"
  gt=$(jq '.matches | length' "$RESULTS/grype_${v}.json")

  syft -q "$img" -o json > "$RESULTS/syft_${v}.json"
  sp=$(jq '.artifacts | length' "$RESULTS/syft_${v}.json")

  # Inventaire du système de fichiers (docker export -> liste tar)
  cid=$(docker create "$img")
  docker export "$cid" | tar -tvf - > "$RESULTS/files_${v}.txt" 2>/dev/null || true
  docker rm "$cid" >/dev/null
  files=$(wc -l < "$RESULTS/files_${v}.txt" | tr -d ' ')
  # On exclut les fichiers que Docker injecte lui-même (.dockerenv, etc/hosts, hostname, resolv.conf, mtab)
  execs=$(awk '$1 ~ /^-/ && $1 ~ /x/ && $NF !~ /(^|\/)\.dockerenv$/ && $NF !~ /^(\.\/)?etc\/(hostname|hosts|resolv\.conf|mtab)$/' "$RESULTS/files_${v}.txt" | wc -l | tr -d ' ')

  has() { grep -Eq "$1" "$RESULTS/files_${v}.txt" && echo yes || echo no; }
  sh=$(has '(^| )(usr/)?s?bin/(ba|a|da)?sh( |$)')
  pm=$(has '(^| )(usr/)?s?bin/(apt|apt-get|apk|dpkg|yum|dnf)( |$)')
  net=$(has '(^| )(usr/)?s?bin/(curl|wget|nc)( |$)')
  usr=$(docker image inspect "$img" --format '{{.Config.User}}')
  [[ -z "$usr" ]] && usr="root"

  echo "$v,$tc,$th,$tm,$tl,$tt,$gt,$sp,$files,$execs,$sh,$pm,$net,$usr" >> "$out"
done
log "Résultats -> results/security.csv"
column -s, -t "$out" 2>/dev/null || cat "$out"
