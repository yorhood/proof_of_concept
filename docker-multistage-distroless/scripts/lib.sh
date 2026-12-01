#!/usr/bin/env bash
# Fonctions et variables communes à tous les scripts.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
RESULTS="$ROOT/results"
IMAGE_NAME="${IMAGE_NAME:-poc-app}"
PORT="${PORT:-18080}"
# shellcheck disable=SC2206
VARIANTS=(${VARIANTS:-standard multistage distroless scratch})
mkdir -p "$RESULTS"

log()  { printf '\033[1;34m[poc]\033[0m %s\n' "$*" >&2; }
warn() { printf '\033[1;33m[warn]\033[0m %s\n' "$*" >&2; }
die()  { printf '\033[1;31m[err]\033[0m %s\n' "$*" >&2; exit 1; }

# Horodatage en millisecondes (bash >= 5 : EPOCHREALTIME ; sinon date GNU)
now_ms() {
  if [[ -n "${EPOCHREALTIME:-}" ]]; then
    local t=${EPOCHREALTIME/[.,]/}
    echo $(( t / 1000 ))
  else
    date +%s%3N
  fi
}

# Lance <variant> (ou une image complète si $2 est fourni), attend /health,
# supprime le conteneur et affiche la durée en ms (-1 si timeout).
# Usage : start_and_wait <nom-conteneur> <image>
start_and_wait() {
  local name="$1" image="$2" t0 t1
  local timeout_ms="${TIMEOUT_MS:-15000}"
  docker rm -f "$name" >/dev/null 2>&1 || true
  t0=$(now_ms)
  docker run -d --name "$name" -p "127.0.0.1:${PORT}:8080" "$image" >/dev/null
  until curl -sf -o /dev/null --max-time 1 "http://127.0.0.1:${PORT}/health"; do
    if (( $(now_ms) - t0 > timeout_ms )); then
      docker rm -f "$name" >/dev/null 2>&1 || true
      echo -1
      return 0
    fi
  done
  t1=$(now_ms)
  docker rm -f "$name" >/dev/null 2>&1 || true
  echo $(( t1 - t0 ))
}
