#!/usr/bin/env bash
# WARM START : image déjà en cache local. Mesure docker run -> premier /health OK.
# Les variantes sont INTERCALÉES à chaque itération pour lisser les dérives
# (cache CPU, thermique, tâches de fond).
source "$(dirname "$0")/lib.sh"
RUNS="${RUNS:-30}"

out="$RESULTS/startup_warm.csv"
echo "variant,run,ms" > "$out"

log "Warm-up (1 run par variante, non comptabilisé)"
for v in "${VARIANTS[@]}"; do start_and_wait "poc-warm-$v" "${IMAGE_NAME}:${v}" >/dev/null; done

log "Mesure : $RUNS itérations x ${#VARIANTS[@]} variantes"
for i in $(seq 1 "$RUNS"); do
  for v in "${VARIANTS[@]}"; do
    ms=$(start_and_wait "poc-warm-$v" "${IMAGE_NAME}:${v}")
    echo "$v,$i,$ms" >> "$out"
  done
  printf '.' >&2
done
echo >&2
log "Résultats -> results/startup_warm.csv"
