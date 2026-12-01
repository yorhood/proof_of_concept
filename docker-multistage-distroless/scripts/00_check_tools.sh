#!/usr/bin/env bash
# Vérifie les prérequis et enregistre les versions utilisées (reproductibilité).
source "$(dirname "$0")/lib.sh"

missing=0
need() { command -v "$1" >/dev/null 2>&1 || { warn "MANQUANT : $1  ($2)"; missing=1; }; }

need docker "https://docs.docker.com/engine/install/"
need curl   "apt install curl"
need jq     "apt install jq"
need trivy  "curl -sfL https://raw.githubusercontent.com/aquasecurity/trivy/main/contrib/install.sh | sh -s -- -b /usr/local/bin"
need grype  "curl -sSfL https://raw.githubusercontent.com/anchore/grype/main/install.sh | sh -s -- -b /usr/local/bin"
need syft   "curl -sSfL https://raw.githubusercontent.com/anchore/syft/main/install.sh | sh -s -- -b /usr/local/bin"
need awk "apt install gawk (ou mawk) - tout awk POSIX convient"
command -v tc >/dev/null 2>&1 || warn "tc absent : le throttling réseau du test cold start sera désactivé (apt install iproute2)"

(( missing == 0 )) || die "Installe les outils manquants puis relance."

docker info >/dev/null 2>&1 || die "Le démon Docker ne répond pas."

{
  echo "date: $(date -u +%FT%TZ)"
  echo "os: $(uname -srm)"
  echo "cpu: $(grep -m1 'model name' /proc/cpuinfo 2>/dev/null | cut -d: -f2 | xargs || sysctl -n machdep.cpu.brand_string 2>/dev/null || echo n/a)"
  echo "docker: $(docker version --format '{{.Server.Version}}')"
  echo "storage: $(docker info --format '{{.Driver}} / snapshotter={{index .DriverStatus 0 1}}' 2>/dev/null || true)"
  echo "trivy: $(trivy --version | head -1)"
  echo "grype: $(grype version 2>/dev/null | grep -m1 '^Version' || true)"
  echo "syft: $(syft version 2>/dev/null | grep -m1 '^Version' || true)"
} | tee "$RESULTS/environment.txt" >&2
log "Prérequis OK -> results/environment.txt"
