# shellcheck shell=bash
# Funções comuns aos scripts do laboratório. Só dependem de bash e curl.

PROM="${PROM:-http://localhost:9090}"
ADMIN="${ADMIN:-http://127.0.0.1:8081}"
# Mesmo intervalo do prometheus.yml: cada amostra de um contador vale 15 s de histórico.
SCRAPE_SECONDS=15

if [[ -t 1 ]]; then
  GREEN=$'\e[32m' YELLOW=$'\e[33m' RED=$'\e[31m' BOLD=$'\e[1m' RESET=$'\e[0m'
else
  GREEN='' YELLOW='' RED='' BOLD='' RESET=''
fi
ok()   { printf '  %s✔%s %s\n' "$GREEN" "$RESET" "$*"; }
warn() { printf '  %s!%s %s\n' "$YELLOW" "$RESET" "$*"; }
fail() { printf '  %s✘%s %s\n' "$RED" "$RESET" "$*"; }
title() { printf '\n%s%s%s\n' "$BOLD" "$*" "$RESET"; }

# prom_scalar 'expr' -> imprime o valor (envolva a consulta em scalar()).
prom_scalar() {
  curl -fsS --max-time 5 --get --data-urlencode "query=$1" "$PROM/api/v1/query" 2>/dev/null \
    | sed -n 's/.*"result":\[[0-9.]*,"\([^"]*\)"\].*/\1/p'
}

prom_ready() { curl -fsS --max-time 3 "$PROM/-/ready" >/dev/null 2>&1; }

# Minutos de dados da checkout-api que o Prometheus tem (inclui o aquecimento).
history_minutes() {
  local n
  n=$(prom_scalar "scalar(count_over_time(http_requests_total{job=\"checkout-api\",route=\"/api/checkout\",code=\"200\"}[15d]))")
  [[ -z "$n" || "$n" == "NaN" ]] && { echo 0; return; }
  echo $(( ${n%.*} * SCRAPE_SECONDS / 60 ))
}
