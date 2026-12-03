#!/usr/bin/env bash
# Espera o Prometheus calcular o primeiro SLI: a partir daí o painel tem dados.
set -euo pipefail
cd "$(dirname "$0")/.."
# shellcheck source=scripts/lib.sh
source scripts/lib.sh

timeout="${1:-300}"
printf 'Esperando o Prometheus calcular o SLI'
for (( waited = 0; waited < timeout; waited += 5 )); do
  v=$(prom_scalar 'scalar(slo:checkout_availability:error_ratio_rate5m)')
  if [[ -n "$v" && "$v" != "NaN" ]]; then
    printf ' pronto (%ds).\n' "$waited"
    exit 0
  fi
  printf '.'
  sleep 5
done
printf '\nO SLI não apareceu em %ds. Veja: docker compose ps && docker compose logs prometheus\n' "$timeout"
exit 1
