# Experimento 01: 20% de erros no checkout

| | |
|---|---|
| **Pergunta** | O alerta de queima rápida acorda alguém a tempo, e só ele? |
| **Comando** | `make chaos-errors` (20% de 503 por 30 minutos) |
| **Rollback** | `make chaos-reset` (efeito imediato) |
| **Pré-requisito** | **~60 min de histórico** e nenhum alerta ativo: `make fresh && make warmup` (ou deixe o laboratório rodando 1 hora). Confira com `make status` |
| **Onde anotar** | `make worksheet EXP=01` cria uma cópia em `results/` (fora do git) |

## Estado estável (antes)

- Burn rate de 5m e 1h abaixo de 1x no Grafana.
- Nenhum alerta em http://localhost:9093.
- Budget de disponibilidade anotado: ______ %

## Hipótese e previsão

20% de erros com budget de 0,5% é um burn rate de **40x**. A razão de erro numa janela é a fração de minutos com falha dentro dela: `20% × t ÷ (minutos de dados na janela)`. Com 1 hora de histórico (H = 60 min), as janelas de 6h, 1d e 3d ainda só têm `60 + t` minutos de dados.

| Condição | Fica verdadeira quando | Em t ≈ |
|---|---|---|
| Fast A: 1h e 5m > 7,2% (14,4x) | `0,2 × t ÷ 60 > 0,072` | 21,6 min |
| Fast B: 6h e 30m > 3% (6x) | `0,2 × t ÷ (60 + t) > 0,03` | **10,6 min** |
| Slow: 1d e 2h > 1,5% (3x) | `0,2 × t ÷ (60 + t) > 0,015` | 4,9 min |
| Slow: 3d e 6h > 0,5% (1x) | `0,2 × t ÷ (60 + t) > 0,005` | 1,5 min |

| Previsão | Quando |
|---|---|
| p99 e tráfego 5xx sobem no Grafana | imediatamente |
| `CheckoutAvailabilityBudgetBurnFast` chega ao **page** (pela condição B) | **~13 min** (10,6 + `for: 2m` + `group_wait`) |
| `...BudgetBurnSlow` | dispara por volta de 17 min, mas é **inibido** pelo critical do mesmo SLO e não chega ao ticket |
| Alerta resolve depois do rollback | **~25 min depois**: a condição B usa a janela curta de 30m, que só cai abaixo de 3% quando sobram menos de 4,5 min de erro dentro dela |
| Budget consumido | ~2,8% do budget mensal (30 min × 20% ÷ 30 dias ÷ 0,5%) |

> Num sistema com **dias** de histórico, as janelas longas não são "encurtadas", e a previsão muda: só a condição A dispara, em ~24 min. Se der tempo, repita o experimento depois de deixar o laboratório rodando de um dia para o outro e compare.

## Condições para abortar

- Qualquer alerta de **outro** serviço disparar.
- O page não chegar em 30 min. Nesse caso, o achado do experimento é que a detecção está quebrada.

## Resultado observado

| Evento | Horário | Δ desde o início |
|---|---|---|
| Início do chaos | | 0 |
| Page recebido (`make alerts`) | | |
| Rollback | | |
| Alerta resolvido | | |

**A hipótese se confirmou?**

**O que aprendi / o que mudaria:**

> Ponto para discutir no postmortem: 13 minutos (ou 24, com histórico longo) com 20% dos pagamentos falhando é aceitável? Se não for, a resposta não é baixar o limiar (isso gera falsos positivos). É acrescentar um SLI mais rápido, como uma sonda sintética, ou um alerta de "erro alto agora" com janela de 5m só para casos extremos.
