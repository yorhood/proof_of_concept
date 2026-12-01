#!/usr/bin/env bash
# Enchaîne tout le PoC. Usage : ./scripts/run_all.sh   (ou `make all`)
# Variables utiles : RUNS=30 (warm) | COLD_RUNS=3 | THROTTLE=50mbit | NO_CACHE=--no-cache
D="$(dirname "$0")"
"$D/00_check_tools.sh"
"$D/01_build.sh"
"$D/02_size.sh"
"$D/03_security.sh"
"$D/07_functional.sh"
"$D/04_startup_warm.sh"
RUNS="${COLD_RUNS:-3}" "$D/05_startup_cold.sh"
"$D/06_report.sh"
echo "Terminé -> results/summary.md"
