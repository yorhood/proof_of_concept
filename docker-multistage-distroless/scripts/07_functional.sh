#!/usr/bin/env bash
# Tests fonctionnels : ce qui marche (ou casse) selon l'image.
#   health   : l'app démarre
#   uid      : utilisateur effectif (0 = root)
#   tz       : fuseau Africa/Lome chargeable (tzdata présent ?)
#   outbound : HTTPS sortant (certificats CA présents ?)  [nécessite Internet]
#   OUTBOUND_URL=https://... pour changer la cible
source "$(dirname "$0")/lib.sh"

out="$RESULTS/functional.csv"
echo "variant,health,uid,tz,outbound" > "$out"
for v in "${VARIANTS[@]}"; do
  name="poc-func-$v"
  docker rm -f "$name" >/dev/null 2>&1 || true
  docker run -d --name "$name" -e OUTBOUND_URL="${OUTBOUND_URL:-https://example.com}" \
    -p "127.0.0.1:${PORT}:8080" "${IMAGE_NAME}:${v}" >/dev/null
  until curl -sf -o /dev/null --max-time 1 "http://127.0.0.1:${PORT}/health"; do sleep 0.1; done

  code() { curl -s -o /dev/null -w '%{http_code}' --max-time 10 "http://127.0.0.1:${PORT}$1"; }
  h=$([[ "$(code /health)" == 200 ]] && echo OK || echo FAIL)
  uid=$(curl -s "http://127.0.0.1:${PORT}/whoami" | jq -r '.uid')
  tz=$([[ "$(code /tz)" == 200 ]] && echo OK || echo FAIL)
  ob=$([[ "$(code /outbound)" == 200 ]] && echo OK || echo FAIL)

  echo "$v,$h,$uid,$tz,$ob" >> "$out"
  docker logs "$name" > "$RESULTS/logs_${v}.txt" 2>&1 || true
  docker rm -f "$name" >/dev/null
done
log "Résultats -> results/functional.csv"
column -s, -t "$out" 2>/dev/null || cat "$out"
