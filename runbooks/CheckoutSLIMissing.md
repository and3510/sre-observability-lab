# CheckoutSLIMissing

**Severidade:** warning
**Significa:** o Prometheus não tem **nenhuma** série `http_requests_total` da checkout-api. Todos os alertas de SLO estão cegos: o serviço pode estar fora do ar e nada vai disparar.

## Verificar

1. O alvo está de pé? Em http://localhost:9090/targets, veja o job `checkout-api`.
   - `DOWN`: o serviço caiu ou o `/metrics` não responde → `docker compose ps` e `docker compose logs checkout-api`.
   - Alvo ausente: alguém mudou o `prometheus.yml`.
2. O alvo está `UP`, mas a série não existe? A métrica foi renomeada num deploy, ou o rótulo `route` mudou. Compare `curl -s localhost:8080/metrics | grep http_requests_total` com o seletor das regras em `scripts/gen-slo-rules.py`.
3. Nenhum tráfego? Sem requisições, o contador não é criado. Veja se o `loadgen` está rodando.

## Por que este alerta existe

Alerta baseado em taxa de erro não dispara quando não há dado nenhum, e "sem dados" costuma ser o pior cenário possível. Este alerta cobre esse ponto cego.
