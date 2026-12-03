# Experimento 02: degradação lenta (2% de erros)

| | |
|---|---|
| **Pergunta** | Um problema pequeno e contínuo vira ticket, **sem** acordar ninguém? |
| **Comando** | `make chaos-slow-burn` (2% de 503 por 60 minutos) |
| **Rollback** | `make chaos-reset` |
| **Pré-requisito** | Laboratório **recém-criado** com ~10 min de histórico: `make fresh && make warmup MINUTES=10` (ou `make fresh` e esperar 10 minutos). Confira com `make status` |
| **Onde anotar** | `make worksheet EXP=02` cria uma cópia em `results/` (fora do git) |

## Por que o laboratório precisa ser novo

2% de erros é um burn rate de 4x. Os alertas lentos olham janelas de 1, 3 e 6 horas. Com dias de histórico saudável, a janela de 3 dias levaria cerca de 18 horas para passar do limiar. **Isso é intencional**: a queima lenta deve ser lenta para disparar. Com um laboratório novo, as janelas só têm alguns minutos de dados, e o comportamento aparece dentro de um experimento de uma hora.

## Hipótese e previsão

Com 10 minutos saudáveis antes do início, a razão de erro nas janelas longas fica em `2% × t ÷ (t + 10)`.

| Previsão | Quando |
|---|---|
| Condição 1x (janelas de 3d e 6h, limiar 0,5%) verdadeira | ~3,5 min |
| `CheckoutAvailabilityBudgetBurnSlow` chega ao **ticket** | ~19 min (somando o `for: 15m`) |
| `...BudgetBurnFast` (page) | **nunca**: 2% nunca passa de 7,2% nem de 3% |

## Resultado observado

| Evento | Horário | Δ desde o início |
|---|---|---|
| Início do chaos | | 0 |
| Ticket recebido | | |
| Algum page? | | |

**A hipótese se confirmou?**

**O que aprendi:**
