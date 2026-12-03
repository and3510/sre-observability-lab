# CheckoutAvailabilityBudgetBurnFast

**Severidade:** critical (page)
**Significa:** o checkout está devolvendo 5xx num ritmo que esgota o error budget de 30 dias em menos de 2 dias (14,4x) ou de 5 dias (6x). Usuários estão falhando ao pagar **agora**.

## Primeiros 5 minutos

1. Abra o painel **Checkout: SLOs e error budget** no Grafana e confira o painel de burn rate: a curva de 5m está subindo ou caindo?
2. Houve deploy recente? Veja o `build_info` no Prometheus (`build_info{service="checkout-api"}`). Se a versão mudou no início do problema, **faça rollback primeiro e investigue depois**.
3. Tem chaos ativo? `make chaos-status`. Num ambiente real, o equivalente é verificar janelas de manutenção e mudanças de infraestrutura.
4. Procure os erros nos logs pelo `request_id`:
   ```bash
   docker compose logs checkout-api | grep "\"code\":5"
   ```

## Mitigar antes de entender

| Sinal | Ação |
|---|---|
| Começou junto com um deploy | Rollback |
| Erros vêm de uma dependência (pagamento, banco) | Ativar o fallback ou o modo degradado, se existir |
| Chaos ativo fora de um game day | `make chaos-reset` e avisar quem iniciou |

## Depois

- Anote os horários (detecção, mitigação, resolução) enquanto estão frescos.
- Se o incidente consumiu mais de 20% do budget, abra um postmortem com o [template](../postmortems/TEMPLATE.md).
