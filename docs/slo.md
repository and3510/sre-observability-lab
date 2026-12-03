# Documento de SLO: checkout-api

| | |
|---|---|
| **Serviço** | checkout-api (`GET /api/checkout`) |
| **Responsável** | Anderson do Vale |
| **Janela** | 30 dias, móvel |
| **Revisão** | trimestral, ou depois de qualquer incidente que consuma mais de 20% do budget |

## Por que estes SLOs

O checkout é a etapa em que o usuário paga. Uma falha aqui é perda direta de receita, e uma resposta lenta faz o usuário desistir. Por isso há dois SLOs: um de **disponibilidade** e outro de **latência**. Tráfego de saúde (`/healthz`) e de métricas (`/metrics`) fica de fora, porque não representa a experiência do usuário.

## SLIs e metas

| SLO | SLI (eventos bons / eventos válidos) | Meta | Error budget em 30 dias |
|---|---|---|---|
| Disponibilidade | requisições sem resposta 5xx / todas as requisições | 99,5% | 0,5% (≈ 3h36min de indisponibilidade total) |
| Latência | requisições em até 300 ms / todas as requisições | 99% | 1% das requisições |

Os SLIs são medidos **no servidor** (`http_requests_total` e `http_request_duration_seconds`). Isso não enxerga falhas de rede entre o usuário e o serviço. Uma melhoria futura seria medir também no load balancer ou com sondas sintéticas (blackbox).

Respostas 4xx contam como **boas**: são erros do cliente (pedido inválido), não do serviço.

## Alertas

Os alertas não disparam por "erro acima de X%". Eles disparam pela **velocidade de consumo do budget** (*burn rate*). Uma taxa de 1x consome o budget exatamente em 30 dias. Acima disso, o budget acaba antes do fim da janela.

| Alerta | Condição | Budget consumido até disparar | Destino |
|---|---|---|---|
| `...BudgetBurnFast` | 14,4x em 1h **e** em 5m, ou 6x em 6h **e** em 30m | 2% ou 5% | page (critical) |
| `...BudgetBurnSlow` | 3x em 1d **e** em 2h, ou 1x em 3d **e** em 6h | 10% | ticket (warning) |

A janela longa diz que o problema é relevante. A curta diz que ele **ainda está acontecendo**, o que faz o alerta se resolver rápido quando o problema acaba. O modelo vem do capítulo 5 do *The Site Reliability Workbook* (Google).

## Política de error budget

| Budget restante | O que acontece |
|---|---|
| > 50% | Deploys normais. Espaço para experimentos (inclusive de chaos). |
| 25% a 50% | Deploys continuam, mas toda mudança arriscada precisa de plano de rollback testado. |
| < 25% | Só correções de confiabilidade e de segurança entram. |
| Esgotado | Congelamento de features até o SLI voltar à meta; postmortem obrigatório. |

A política só funciona se for combinada **antes** com quem desenvolve. Ela troca a discussão "o time de ops não deixa subir" por um número que todos acompanham no painel.
