# CheckoutLatencyBudgetBurnFast

**Severidade:** critical (page)
**Significa:** requisições acima de 300 ms estão consumindo o budget de latência (14,4x ou 6x o ritmo sustentável). O serviço responde, mas devagar, e usuário lento é usuário que desiste.

## Primeiros 5 minutos

1. No Grafana, compare os painéis **Latência (p50 e p99)** e **Tráfego por código**.
   - Só o p99 subiu: um subconjunto das requisições está lento (dependência, lock, uma réplica).
   - O p50 subiu junto: o serviço inteiro está lento (CPU, GC, banco saturado).
2. O tráfego aumentou? Pode ser falta de capacidade, não um defeito.
3. Logs das requisições lentas (o serviço registra toda requisição acima de 300 ms):
   ```bash
   docker compose logs checkout-api | grep "requisição com problema"
   ```
4. Chaos ativo? `make chaos-status`

## Mitigar

- Deploy recente: rollback.
- Falta de capacidade: escalar horizontalmente.
- Dependência lenta: reduzir o timeout e ativar o fallback, para falhar rápido em vez de prender a requisição.
