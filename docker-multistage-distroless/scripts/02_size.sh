#!/usr/bin/env bash
# Taille décompressée (disque), taille compressée (~pull) et nombre de couches.
source "$(dirname "$0")/lib.sh"

out="$RESULTS/size.csv"
echo "variant,disk_bytes,compressed_bytes,layers" > "$out"
for v in "${VARIANTS[@]}"; do
  img="${IMAGE_NAME}:${v}"
  # Taille DÉCOMPRESSÉE = somme des tailles de fichiers du rootfs exporté.
  # (Avec le store containerd, `docker image inspect .Size` renvoie la taille COMPRESSÉE : inutilisable ici.)
  cid=$(docker create "$img")
  disk=$(docker export "$cid" | tar -tvf - 2>/dev/null | awk '$1 ~ /^-/ { s += $3 } END { printf "%d", s }')
  docker rm "$cid" >/dev/null
  # Approximation de la taille de pull : archive de l'image compressée.
  # (La valeur exacte issue du manifeste du registre est mesurée par 05_startup_cold.sh)
  comp=$(docker save "$img" | gzip -c | wc -c | tr -d ' ')
  layers=$(docker image inspect "$img" --format '{{len .RootFS.Layers}}')
  echo "$v,$disk,$comp,$layers" >> "$out"
  docker history --no-trunc --format '{{.Size}}\t{{.CreatedBy}}' "$img" > "$RESULTS/history_${v}.txt"
done
log "Résultats -> results/size.csv"
column -s, -t "$out" 2>/dev/null || cat "$out"
