# Experimento 03: +400 ms em metade das requisições

| | |
|---|---|
| **Pergunta** | O SLO de latência pega um problema que o de disponibilidade não enxerga? |
| **Comando** | `make chaos-latency` (+400 ms em 50% das requisições por 30 minutos) |
| **Rollback** | `make chaos-reset` |
| **Pré-requisito** | **~60 min de histórico** e nenhum alerta ativo: `make fresh && make warmup` (ou deixe o laboratório rodando 1 hora). Confira com `make status` |
| **Onde anotar** | `make worksheet EXP=03` cria uma cópia em `results/` (fora do git) |

## Hipótese e previsão

Todas as respostas continuam com código 200, então **nenhum** alerta de disponibilidade deve disparar. Mas 50% das requisições passam de 300 ms, um burn rate de **50x** sobre o budget de latência (1%).

| Condição (budget de latência = 1%) | Fica verdadeira quando | Em t ≈ |
|---|---|---|
| Fast A: 1h e 5m > 14,4% | `0,5 × t ÷ 60 > 0,144` | 17,3 min |
| Fast B: 6h e 30m > 6% | `0,5 × t ÷ (60 + t) > 0,06` | **8,2 min** |

| Previsão | Quando |
|---|---|
| p99 sobe para ~450 ms; p50 continua perto de 50 ms (só metade é afetada) | imediatamente |
| `CheckoutLatencyBudgetBurnFast` chega ao **page** | **~11 min** |
| Algum alerta de disponibilidade | **nenhum** |
| Alerta resolve depois do rollback | ~26 min depois (janela curta de 30m) |

## Resultado observado

| Evento | Horário | Δ desde o início |
|---|---|---|
| Início do chaos | | 0 |
| p99 no Grafana | | |
| Page recebido | | |
| Alerta de disponibilidade? | | |

**A hipótese se confirmou?**

**O que aprendi:**
