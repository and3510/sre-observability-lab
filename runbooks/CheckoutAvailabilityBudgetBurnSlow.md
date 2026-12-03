# CheckoutAvailabilityBudgetBurnSlow

**Severidade:** warning (ticket)
**Significa:** uma taxa de erro pequena e constante está consumindo o budget mais rápido que o sustentável (3x ou 1x). Ninguém precisa acordar, mas, se nada mudar, o SLO estoura antes do fim da janela.

## Primeiros 5 minutos

1. Abra o painel **Checkout: SLOs e error budget** no Grafana e confira o painel de burn rate: a curva de 5m está subindo ou caindo?
2. Houve deploy recente? Veja o `build_info` no Prometheus (`build_info{service="checkout-api"}`). Se a versão mudou no início do problema, **faça rollback primeiro e investigue depois**.
3. Tem chaos ativo? `make chaos-status`. Num ambiente real, o equivalente é verificar janelas de manutenção e mudanças de infraestrutura.
4. Procure os erros nos logs pelo `request_id`:
   ```bash
   docker compose logs checkout-api | grep "\"code\":5"
   ```

## O que costuma ser

- Uma dependência instável, com timeouts esporádicos.
- Um caso específico de requisição que sempre falha (um tipo de cartão, uma região).
- Uma réplica doente atrás do balanceador.

## Ação

Abra um ticket com prioridade para esta semana. Não é incidente, é dívida de confiabilidade. Confira o budget restante no painel e aplique a [política de error budget](../docs/slo.md#política-de-error-budget).
