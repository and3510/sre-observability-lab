#!/usr/bin/env bash
# Injeta falhas na checkout-api pela porta de administração.
#   ./chaos/chaos.sh errors 0.2 10m     20% de respostas 503 por 10 minutos
#   ./chaos/chaos.sh latency 800 0.5 15m 50% das requisições com +800 ms por 15 minutos
#   ./chaos/chaos.sh status
#   ./chaos/chaos.sh reset
set -euo pipefail
ADMIN="${ADMIN:-http://127.0.0.1:8081}"

usage() { sed -n '2,6p' "$0" | sed 's/^# \{0,1\}//'; exit 1; }

case "${1:-}" in
  errors)
    [[ $# -eq 3 ]] || usage
    body=$(printf '{"error_rate":%s,"duration":"%s"}' "$2" "$3") ;;
  latency)
    [[ $# -eq 4 ]] || usage
    body=$(printf '{"latency_ms":%s,"latency_rate":%s,"duration":"%s"}' "$2" "$3" "$4") ;;
  status)
    curl -fsS "$ADMIN/chaos"; echo; exit 0 ;;
  reset)
    curl -fsS -X DELETE "$ADMIN/chaos"; echo "chaos desligado"; exit 0 ;;
  *) usage ;;
esac

echo "$(date -u +%FT%TZ) aplicando: $body" | tee -a chaos/journal.log
curl -fsS -X PUT "$ADMIN/chaos" -H 'Content-Type: application/json' -d "$body"; echo
