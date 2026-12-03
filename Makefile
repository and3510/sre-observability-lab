PROM_IMAGE := prom/prometheus:v3.5.0
AM_IMAGE   := prom/alertmanager:v0.28.1
PROMTOOL   := docker run --rm -v $(CURDIR):/lab -w /lab --entrypoint promtool $(PROM_IMAGE)
AMTOOL     := docker run --rm -v $(CURDIR):/lab -w /lab --entrypoint amtool $(AM_IMAGE)

.DEFAULT_GOAL := help
MINUTES    ?= 60

.PHONY: help doctor up down fresh status warmup logs alerts worksheet postmortem \
        test lint rules-gen rules-check rules config check \
        chaos-errors chaos-slow-burn chaos-latency chaos-status chaos-reset

help: ## Lista os alvos
	@grep -E '^[a-zA-Z_-]+:.*?## ' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-16s\033[0m %s\n", $$1, $$2}'

# ---------------------------------------------------------------- laboratório
doctor: ## Confere se a máquina consegue rodar o laboratório
	@./scripts/doctor.sh

up: ## Sobe o laboratório e espera o primeiro SLI ser calculado
	docker compose up -d --build --wait
	@./scripts/wait-ready.sh
	@echo "Grafana: http://localhost:3000 | Prometheus: http://localhost:9090 | Alertmanager: http://localhost:9093"

down: ## Derruba e apaga os dados
	docker compose down -v

fresh: down up ## Recomeça do zero (apaga o histórico do Prometheus)

status: ## Estado do laboratório e quais experimentos estão prontos
	@./scripts/status.sh

warmup: ## Importa MINUTES (padrão 60) de histórico saudável num laboratório novo
	@./scripts/warmup.sh $(MINUTES)

logs: ## Logs da API e do gerador de carga
	docker compose logs -f checkout-api loadgen

alerts: ## Mostra os alertas que chegam ao "pager" e à fila de tickets
	docker compose logs -f alert-sink

worksheet: ## Copia o experimento EXP (ex: EXP=01) para results/, onde você anota o resultado
	@./scripts/worksheet.sh $(EXP)

postmortem: ## Cria um postmortem em results/ a partir do template
	@./scripts/worksheet.sh postmortem

# ---------------------------------------------------------------- chaos
chaos-errors: ## Experimento 1: 20% de erros por 30 min (deve gerar page)
	./chaos/chaos.sh errors 0.2 30m

chaos-slow-burn: ## Experimento 2: 2% de erros por 60 min (deve gerar ticket, não page)
	./chaos/chaos.sh errors 0.02 60m

chaos-latency: ## Experimento 3: +400 ms em 50% das requisições por 30 min
	./chaos/chaos.sh latency 400 0.5 30m

chaos-status: ## Mostra o chaos em vigor
	./chaos/chaos.sh status

chaos-reset: ## Desliga qualquer chaos (rollback do experimento)
	./chaos/chaos.sh reset

# ---------------------------------------------------------------- qualidade
test: ## Testes Go com race detector
	go test -race -cover ./...

lint: ## gofmt + go vet + shellcheck
	@test -z "$$(gofmt -l .)" || (gofmt -l . && exit 1)
	go vet ./...
	@command -v shellcheck >/dev/null && shellcheck -x chaos/chaos.sh scripts/*.sh || echo "shellcheck não instalado, pulando"

rules-gen: ## Regenera as regras de SLO a partir do script
	python3 scripts/gen-slo-rules.py

rules-check: ## Falha se as regras em prometheus/rules/ não baterem com o gerador
	@./scripts/rules-check.sh

rules: ## Valida e testa as regras com promtool
	$(PROMTOOL) check config prometheus/prometheus.yml --syntax-only
	$(PROMTOOL) check rules prometheus/rules/slo-recording.yml prometheus/rules/slo-alerts.yml
	$(PROMTOOL) test rules $(wildcard prometheus/tests/*.yml)

config: ## Valida Alertmanager e docker compose
	$(AMTOOL) check-config alertmanager/alertmanager.yml
	docker compose config --quiet

check: lint test rules-check rules config ## Todas as validações (lint, testes, regras, configs)
