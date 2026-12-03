#!/usr/bin/env bash
# Aquecimento: importa no Prometheus N minutos de tráfego saudável *antes* do
# primeiro dado real, para os experimentos não precisarem de 1 hora de espera.
#   make warmup              60 min (experimentos 01 e 03)
#   make warmup MINUTES=10   10 min (experimento 02)
#
# Como funciona: o labtool gera o histórico em OpenMetrics terminando 15 s antes
# do dado mais antigo do Prometheus, o promtool transforma isso em blocos do TSDB
# e o Prometheus os carrega ao reiniciar. Como os blocos não se sobrepõem ao que
# já foi coletado, nada é sobrescrito.
set -euo pipefail
cd "$(dirname "$0")/.."
# shellcheck source=scripts/lib.sh
source scripts/lib.sh

minutes="${1:-60}"
if ! [[ "$minutes" =~ ^[0-9]+$ ]] || (( minutes < 1 || minutes > 1440 )); then
  echo "MINUTES precisa ser um número entre 1 e 1440"; exit 1
fi

prom_ready || { echo "Prometheus não está rodando. Rode: make up"; exit 1; }

hist=$(history_minutes)
if (( hist > 30 )); then
  cat <<EOF
O laboratório já tem ${hist} min de histórico. O aquecimento só serve para um
laboratório novo, senão as contas dos experimentos deixam de valer.
Para recomeçar do zero:  make fresh && make warmup MINUTES=${minutes}
EOF
  exit 1
fi

head_min=$(curl -fsS "$PROM/api/v1/status/tsdb" | sed -n 's/.*"headStats":{[^}]*"minTime":\([0-9]*\).*/\1/p')
[[ -n "$head_min" ]] || { echo "não consegui ler o início dos dados do Prometheus"; exit 1; }
end=$(( head_min - SCRAPE_SECONDS * 1000 ))

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
chmod 755 "$tmp" # o promtool roda como nobody dentro do container

echo "Gerando ${minutes} min de tráfego saudável (20 req/s, sem erros)..."
docker compose run --rm --no-deps -T --entrypoint /usr/local/bin/labtool checkout-api \
  history -minutes "$minutes" -end "$end" > "$tmp/history.om" 2>/dev/null
chmod 644 "$tmp/history.om"

echo "Parando o Prometheus para gravar os blocos..."
docker compose stop prometheus 2>/dev/null
# /prometheus/data é o --storage.tsdb.path do docker-compose.yml.
docker compose run --rm --no-deps -T -v "$tmp:/backfill:ro" --entrypoint promtool prometheus \
  tsdb create-blocks-from openmetrics /backfill/history.om /prometheus/data >/dev/null 2>"$tmp/err" \
  || { cat "$tmp/err"; docker compose start prometheus; exit 1; }

echo "Subindo o Prometheus de volta..."
docker compose up -d --wait prometheus 2>/dev/null
scripts/wait-ready.sh 120

echo "Histórico agora: $(history_minutes) min. Confira com: make status"
