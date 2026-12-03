# Desafios

Depois de rodar os três experimentos, estes desafios testam se o modelo mental ficou de pé. Cada um tem uma dica e uma resposta escondidas: tente antes de abrir.

| # | Desafio | Nível | Precisa do laboratório rodando? |
|---|---|---|---|
| 1 | [Cadê o ticket?](#1-cadê-o-ticket) | iniciante | sim |
| 2 | [Quanto custou o incidente?](#2-quanto-custou-o-incidente) | iniciante | sim |
| 3 | [Subir a meta para 99,9%](#3-subir-a-meta-para-999) | intermediário | não (`make rules`) |
| 4 | [Sabotar o alerta](#4-sabotar-o-alerta) | intermediário | não (`make rules`) |
| 5 | [Escrever um teste de alerta](#5-escrever-um-teste-de-alerta) | intermediário | não (`make rules`) |
| 6 | [Derrubar a API inteira](#6-derrubar-a-api-inteira) | avançado | sim |

Os desafios 3, 4 e 5 alteram arquivos versionados. Para desfazer, use `git checkout -- scripts prometheus` e depois `make rules-gen`.

---

## 1. Cadê o ticket?

No experimento 01, o `CheckoutAvailabilityBudgetBurnSlow` também fica verdadeiro, mas nada chega na fila de tickets (`make alerts`). **Por quê?** Mostre onde isso está configurado e onde dá para ver acontecendo.

<details><summary>Dica</summary>

O Prometheus avalia o alerta normalmente. A decisão de não entregar é de outro componente.
</details>

<details><summary>Resposta</summary>

É a `inhibit_rules` do [alertmanager.yml](../alertmanager/alertmanager.yml): quando existe um alerta `critical` de um SLO, os `warning` com o mesmo label `slo` são suprimidos. Quem já foi acordado pelo page não precisa de um ticket dizendo a mesma coisa.

Para ver acontecendo, durante o experimento abra http://localhost:9093 e marque **Inhibited** nos filtros: o alerta lento aparece lá. No Prometheus (http://localhost:9090/alerts) ele aparece como *firing*, porque a inibição acontece depois.
</details>

---

## 2. Quanto custou o incidente?

Depois de um experimento, escreva **uma consulta PromQL** que responda: quantas requisições falharam no total, e quanto do error budget de 30 dias isso consumiu?

<details><summary>Dica</summary>

`increase()` sobre a janela do experimento dá o número de falhas. Para o budget, existe uma regra gravada pronta. Compare o valor antes e depois.
</details>

<details><summary>Resposta</summary>

```promql
# requisições com falha na última hora
sum(increase(http_requests_total{job="checkout-api",route="/api/checkout",code=~"5.."}[1h]))

# fração do budget que resta (1 = intacto)
slo:checkout_availability:error_budget_remaining
```

Atenção: no laboratório, a janela de 30 dias só tem o histórico que existe. O `error_budget_remaining` mostra o consumo **em relação ao tráfego que o Prometheus viu**, não em relação a 30 dias de tráfego. Por isso o painel mostra um consumo bem maior que os ~2,8% da previsão. Num sistema com 30 dias de dados, os dois números convergem.
</details>

---

## 3. Subir a meta para 99,9%

O time de produto pediu 99,9% de disponibilidade em vez de 99,5%.

1. **Antes de mudar qualquer coisa**, recalcule a previsão do experimento 01: em quanto tempo chega o page com 60 min de histórico?
2. Mude a meta em [`scripts/gen-slo-rules.py`](../scripts/gen-slo-rules.py), rode `make rules-gen` e depois `make rules`. Algum teste quebra? O que isso diz sobre a mudança?

<details><summary>Dica</summary>

O budget cai de 0,5% para 0,1%. Os fatores de burn rate (14,4x e 6x) continuam os mesmos, mas os limiares em porcentagem de erro ficam 5 vezes menores.
</details>

<details><summary>Resposta</summary>

**1.** Limiares: condição A = 14,4 × 0,1% = 1,44%; condição B = 6 × 0,1% = 0,6%.

| Condição | Fica verdadeira quando | Em t ≈ |
|---|---|---|
| A: 1h e 5m > 1,44% | `0,2 × t ÷ 60 > 0,0144` | 4,3 min |
| B: 6h e 30m > 0,6% | `0,2 × t ÷ (60 + t) > 0,006` | **1,9 min** |

Page em ~4,5 min (1,9 + `for: 2m` + `group_wait`), contra ~13 min com 99,5%. E os mesmos 30 minutos a 20% consomem ~14% do budget, não 2,8%.

**2.** O teste `queima-lenta-disponibilidade` falha: com 99,9%, os 2% de erros contínuos são **20x** o ritmo sustentável, e o que era ticket passa a ser page. O teste está certo em falhar. Uma meta mais alta não é "só um número": muda quem é acordado e quando. Antes de aceitar 99,9%, a pergunta para o time de produto é se o serviço consegue de fato entregar isso (veja o histórico do SLI) e se alguém topa ser acordado por 2% de erros.
</details>

---

## 4. Sabotar o alerta

Os alertas têm testes para pegar erros de configuração. Prove isso: faça **duas** alterações no [gerador de regras](../scripts/gen-slo-rules.py) que pareçam inofensivas, mas que quebrem o comportamento. Rode `make rules-gen && make rules` e veja qual teste pega cada uma.

Sugestões, se não quiser inventar:

- a. Mudar o `for` do `BudgetBurnFast` de `2m` para `15m` ("para evitar alarme falso").
- b. Tirar o `or vector(0)` do SLI de disponibilidade ("para simplificar a consulta").

<details><summary>Resposta</summary>

- **a.** O `queima-rapida-disponibilidade` e o `queima-rapida-latencia` falham: em 10 minutos o page deveria ter chegado e não chegou (`got: []`). Mais `for` é mais tempo com usuários falhando sem ninguém saber.
- **b.** O `saudavel` falha: com zero erros, a série de 5xx não existe, `sum(...)` não devolve nada e o SLI vira **vazio** em vez de **0** (`got: nil`). No Grafana isso aparece como "No data" exatamente quando o serviço está perfeito, e o painel de budget some.

Repare que mudar um **fator** (por exemplo, 14,4 → 144) quase não muda o comportamento nos testes atuais, porque a condição de 6x ainda dispara o page. Boa pergunta para pensar: que cenário de teste pegaria essa mudança?
</details>

---

## 5. Escrever um teste de alerta

Escreva um arquivo `prometheus/tests/desafio_test.yml` com dois cenários, ambos com **6 horas saudáveis** antes:

1. **5 minutos com 10% de erros:** *não* deve gerar page.
2. **5 minutos fora do ar (100% de erros):** *deve* gerar page.

Rode com `make rules` (ele testa todo arquivo em `prometheus/tests/`) ou direto:

```bash
docker run --rm -v "$PWD:/lab" -w /lab --entrypoint promtool prom/prometheus:v3.5.0 \
  test rules prometheus/tests/desafio_test.yml
```

<details><summary>Dica</summary>

Use [`slo_test.yml`](../prometheus/tests/slo_test.yml) como modelo. A notação `a+bxn` gera `n+1` valores começando em `a` e somando `b`. Dá para encadear trechos separados por espaço. Com `interval: 1m` e 1000 requisições por minuto, 6 horas são `0+1000x360`.

Antes de escrever, faça a conta: a condição A precisa de mais de 7,2% de erro na janela de **1 hora**. Quanto dá 5 minutos a 10% dentro de 1 hora? E a 100%?
</details>

<details><summary>Resposta</summary>

A conta: 5 min a 10% dentro de 1h = 0,83% (bem abaixo de 7,2%). 5 min a 100% = 8,3% (acima). A janela de 5m confirma que ainda está acontecendo, e o `for: 2m` fecha por volta do minuto 6,5 depois do início.

```yaml
rule_files:
  - ../rules/slo-recording.yml
  - ../rules/slo-alerts.yml

evaluation_interval: 30s

tests:
  - name: falha-curta-parcial
    interval: 1m
    input_series:
      - series: 'http_requests_total{job="checkout-api",route="/api/checkout",method="GET",code="200"}'
        values: '0+1000x360 360900+900x4 365500+1000x59'
      - series: 'http_requests_total{job="checkout-api",route="/api/checkout",method="GET",code="503"}'
        values: '0x360 100+100x4 500x60'
    alert_rule_test:
      - { eval_time: 368m, alertname: CheckoutAvailabilityBudgetBurnFast, exp_alerts: [] }
      - { eval_time: 380m, alertname: CheckoutAvailabilityBudgetBurnFast, exp_alerts: [] }

  - name: falha-curta-total
    interval: 1m
    input_series:
      - series: 'http_requests_total{job="checkout-api",route="/api/checkout",method="GET",code="200"}'
        values: '0+1000x360 360000x4 361000+1000x59'
      - series: 'http_requests_total{job="checkout-api",route="/api/checkout",method="GET",code="503"}'
        values: '0x360 1000+1000x4 5000x60'
    alert_rule_test:
      - { eval_time: 364m, alertname: CheckoutAvailabilityBudgetBurnFast, exp_alerts: [] }
      - eval_time: 368m
        alertname: CheckoutAvailabilityBudgetBurnFast
        exp_alerts:
          - exp_labels:
              severity: critical
              slo: checkout-availability
            exp_annotations:
              summary: "Disponibilidade do checkout queimando o error budget a 14.4x ou 6x o ritmo sustentável"
              runbook_url: "https://github.com/and3510/sre-observability-lab/blob/main/runbooks/CheckoutAvailabilityBudgetBurnFast.md"
```

As 6 horas saudáveis importam: sem elas, as janelas longas só enxergariam os poucos minutos do teste, e até a falha parcial geraria page (é o mesmo efeito que o [README do chaos](../chaos/README.md) explica para o laboratório).
</details>

---

## 6. Derrubar a API inteira

Os experimentos injetam erros, mas a API continua de pé. E se ela cair de vez?

**Antes de rodar, escreva sua previsão:** qual alerta dispara, em quanto tempo, e ele vira page ou ticket?

```bash
make worksheet EXP=01                  # use como rascunho para a previsão
docker compose stop checkout-api       # o "incidente"
make alerts                            # observe por 10 minutos
docker compose start checkout-api      # rollback
```

<details><summary>Dica</summary>

Os SLIs são medidos **no servidor**, a partir do `http_requests_total` que a própria API expõe. O que acontece com essa métrica quando não há servidor para expô-la? Leia a regra do `CheckoutSLIMissing` em [slo-alerts.yml](../prometheus/rules/slo-alerts.yml).
</details>

<details><summary>Resposta</summary>

RESPOSTA_DESAFIO_6
</details>
