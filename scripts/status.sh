#!/usr/bin/env bash
# Fotografia do laboratório e de quais experimentos dá para rodar agora: make status
set -uo pipefail
cd "$(dirname "$0")/.." || exit 1
# shellcheck source=scripts/lib.sh
source scripts/lib.sh

title "Containers"
docker compose ps -a --format '  {{.Service}}\t{{.Status}}' | column -t -s $'\t' | sed 's/^/  /'

if ! prom_ready; then
  echo
  fail "Prometheus não responde em $PROM. Suba o laboratório com: make up"
  exit 1
fi

title "Estado"
hist=$(history_minutes)
ok "histórico no Prometheus: ${hist} min"

for slo in availability latency; do
  b=$(prom_scalar "scalar(slo:checkout_${slo}:error_budget_remaining)")
  [[ -n "$b" && "$b" != "NaN" ]] && ok "budget restante ($slo): $(awk -v b="$b" 'BEGIN { printf "%.1f%%", b * 100 }')"
done

chaos=$(curl -fsS --max-time 3 "$ADMIN/chaos" 2>/dev/null || true)
chaos_on=0
if [[ "$chaos" =~ \"error_rate\":0[,}] && "$chaos" =~ \"latency_ms\":0[,}] ]]; then
  ok "chaos: desligado"
elif [[ -n "$chaos" ]]; then
  chaos_on=1
  warn "chaos ATIVO: $chaos   (rollback: make chaos-reset)"
else
  warn "não consegui ler o estado do chaos em $ADMIN"
fi

alerts=$(curl -fsS --max-time 5 --get --data-urlencode 'query=ALERTS' "$PROM/api/v1/query" 2>/dev/null \
  | grep -o '"alertname":"[^"]*","alertstate":"[^"]*"' \
  | sed 's/"alertname":"\([^"]*\)","alertstate":"\([^"]*\)"/\1 (\2)/' | sort -u)
if [[ -z "$alerts" ]]; then
  ok "nenhum alerta pendente ou disparado"
else
  while read -r a; do warn "alerta: $a"; done <<<"$alerts"
fi

title "Experimentos"
if (( chaos_on )); then
  warn "há um experimento em andamento. Termine (make chaos-reset) antes de começar outro."
elif [[ -n "$alerts" ]]; then
  warn "espere os alertas resolverem: um experimento novo começaria com o estado estável sujo."
fi

if (( hist >= 50 && hist <= 120 )); then
  ok "01 e 03: prontos (previsões calculadas para ~60 min de histórico; você tem ${hist})"
elif (( hist < 50 )); then
  warn "01 e 03: faltam $((60 - hist)) min de histórico. Espere ou rode: make warmup (num laboratório novo)"
else
  warn "01 e 03: ${hist} min de histórico. As previsões assumem ~60; refaça a conta com H=${hist} ou use make fresh && make warmup"
fi

if (( hist >= 8 && hist <= 20 )); then
  ok "02: pronto (previsão calculada para ~10 min de histórico; você tem ${hist})"
elif (( hist < 8 )); then
  warn "02: faltam $((10 - hist)) min de histórico"
else
  warn "02: precisa de um laboratório novo (~10 min de histórico): make fresh, depois espere 10 min ou rode make warmup MINUTES=10"
fi
