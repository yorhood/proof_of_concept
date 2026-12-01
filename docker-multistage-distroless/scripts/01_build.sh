#!/usr/bin/env bash
# Construit les 4 images et mesure le temps de build (informatif).
source "$(dirname "$0")/lib.sh"
NO_CACHE="${NO_CACHE:-}"   # NO_CACHE=--no-cache pour un build à froid
# BUILD_ARGS="--build-arg GO_VERSION=1.24" pour changer de version de base

out="$RESULTS/build_time.csv"
echo "variant,build_seconds" > "$out"
for v in "${VARIANTS[@]}"; do
  log "Build $v"
  t0=$(now_ms)
  docker build $NO_CACHE ${BUILD_ARGS:-} -f "$ROOT/dockerfiles/Dockerfile.$v" -t "${IMAGE_NAME}:${v}" "$ROOT/app" >"$RESULTS/build_${v}.log" 2>&1 \
    || { tail -20 "$RESULTS/build_${v}.log"; die "Build $v en échec"; }
  t1=$(now_ms)
  echo "$v,$(( (t1 - t0) / 1000 ))" >> "$out"
done
log "Images construites :"
docker images "${IMAGE_NAME}" --format 'table {{.Repository}}:{{.Tag}}\t{{.Size}}'
