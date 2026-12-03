# sre-observability-lab

Laboratório prático de **Site Reliability Engineering** que roda inteiro na sua máquina com Docker. Você sobe um serviço de checkout instrumentado, provoca incidentes de propósito e acompanha o ciclo completo de confiabilidade:

**SLO definido → SLI medido → alerta por burn rate (testado) → runbook → experimento de chaos com previsão → postmortem**

Muitos laboratórios de observabilidade param em "subi o Prometheus e o Grafana". Este vai até as perguntas seguintes: *o que significa estar saudável? Quando acordar alguém? Como provar que o alerta funciona antes do incidente?*

**O que você vai praticar**

- Ler um painel de SLO e de error budget e entender o que é *burn rate*.
- Prever, com uma conta, quando um alerta vai disparar, e depois conferir se acertou.
- Diferenciar um **page** (acorda alguém agora) de um **ticket** (fila do dia seguinte).
- Seguir um runbook, fazer rollback e escrever um postmortem sem culpados.
- Testar regras de alerta com `promtool` antes de precisar delas.

| | |
|---|---|
| **Tempo** | ~15 min para subir e explorar; ~45 min por experimento |
| **Precisa de** | Docker com Compose v2, ~500 MB de RAM livres, portas 3000, 8080, 8081, 9090 e 9093 livres |
| **Opcional** | Go, Python 3 e shellcheck, só para rodar `make check` (testes e validações) |
| **Nível** | Quem já sabe o que são Prometheus e Grafana. Não precisa saber PromQL |

## Começo rápido

```bash
git clone https://github.com/and3510/sre-observability-lab.git
cd sre-observability-lab
make doctor   # confere Docker, portas e memória
make up       # sobe tudo e espera o primeiro SLI (~1 min; o primeiro build leva mais)
make status   # mostra o estado e quais experimentos estão prontos
```

| Onde | Endereço |
|---|---|
| Grafana (abre direto no painel de SLO, sem login) | http://localhost:3000 |
| Prometheus | http://localhost:9090 |
| Alertmanager | http://localhost:9093 |
| "Pager" e fila de tickets | `make alerts` (num terminal separado) |

Para terminar: `make down` derruba tudo e apaga os dados.

## Roteiro guiado

Siga na ordem. Cada passo diz o que você deve ver. Se algo não bater, veja a [solução de problemas](docs/troubleshooting.md).

### 1. Entenda o estado estável (10 min)

Abra o Grafana e leia o [documento de SLO](docs/slo.md) em paralelo.

**Você deve ver:** SLOs de 30 dias perto de 100%, budget restante em 100%, burn rate perto de 0 e p99 abaixo de 100 ms. O painel "Chaos ativo" fica zerado.

> Pergunta para responder antes de seguir: com uma meta de 99,5%, quantos minutos de indisponibilidade total cabem em 30 dias?

### 2. Prepare o histórico (1 min)

As previsões dos experimentos dependem de quanto histórico o Prometheus tem (o [README do chaos](chaos/README.md) explica por quê). Em vez de esperar uma hora, importe 60 minutos de tráfego saudável:

```bash
make warmup
make status
```

**Você deve ver:** `histórico no Prometheus: 60 min` e `01 e 03: prontos`.

### 3. Experimento 01: 20% de erros (~45 min)

Abra o [experimento 01](chaos/experiments/01-erros-20-porcento.md) e **leia a previsão antes de rodar**. Depois:

```bash
make worksheet EXP=01   # cria sua cópia para anotar, em results/
make alerts             # em outro terminal: o "pager"
make chaos-errors       # começa o incidente; anote o horário
```

**Você deve ver:** a linha de 5xx subir no Grafana na hora. O page `CheckoutAvailabilityBudgetBurnFast` chega em `make alerts` por volta de 13 minutos depois, com o link do runbook. Nenhum ticket chega.

> O "budget restante" fica negativo em poucos minutos. Isso é esperado: a janela de 30 dias só tem o histórico que existe (~1 hora), e o consumo é calculado sobre ele. O [desafio 2](docs/desafios.md#2-quanto-custou-o-incidente) explica a conta.

Quando o page chegar, faça o papel de plantonista: abra o [runbook](runbooks/CheckoutAvailabilityBudgetBurnFast.md) do link, siga os primeiros passos e faça o rollback:

```bash
make chaos-reset
```

**Você deve ver:** o burn rate de 5m cair na hora. O alerta só resolve uns 25 minutos depois. Por quê? A resposta está no experimento.

Compare com o [resultado de referência](chaos/exemplos/01-resultado.md), observado numa execução real.

### 4. Escreva o postmortem (15 min)

```bash
make postmortem
```

Use o `chaos/journal.log` e os seus horários para montar a linha do tempo. O template conduz o resto.

### 5. Experimentos 02 e 03

| # | Experimento | Pergunta | Preparar | Rodar |
|---|---|---|---|---|
| 02 | [2% de erros contínuos](chaos/experiments/02-queima-lenta.md) | Um problema pequeno vira ticket sem acordar ninguém? | `make fresh && make warmup MINUTES=10` | `make chaos-slow-burn` |
| 03 | [+400 ms em 50% das requisições](chaos/experiments/03-latencia.md) | O SLO de latência pega o que o de disponibilidade não vê? | `make fresh && make warmup` | `make chaos-latency` |

`make fresh` apaga o histórico e recomeça do zero, para cada experimento partir de um estado conhecido.

### 6. Desafios

Seis [desafios](docs/desafios.md), do iniciante ao avançado, com dica e resposta escondidas. Por exemplo: por que o ticket some no experimento 01, o que muda ao subir a meta para 99,9%, como escrever um teste de alerta e o que acontece quando a API cai de vez.

## Comandos

| Comando | O que faz |
|---|---|
| `make doctor` | Confere se a máquina consegue rodar o laboratório |
| `make up` / `make down` | Sobe (e espera ficar pronto) / derruba e apaga os dados |
| `make fresh` | Recomeça do zero |
| `make status` | Containers, histórico, budget, chaos ativo, alertas e experimentos prontos |
| `make warmup [MINUTES=60]` | Importa histórico saudável num laboratório novo |
| `make alerts` / `make logs` | Acompanha o "pager" / os logs da API e do gerador de carga |
| `make chaos-errors`, `chaos-slow-burn`, `chaos-latency` | Iniciam os experimentos 01, 02 e 03 |
| `make chaos-status` / `make chaos-reset` | Mostra / desliga o chaos (rollback) |
| `make worksheet EXP=01` / `make postmortem` | Criam sua cópia para anotar em `results/` (fora do git) |
| `make check` | Todas as validações: gofmt, vet, testes, shellcheck, regras atualizadas, promtool, amtool |

Para injetar falhas com outros valores, use o script direto: `./chaos/chaos.sh errors 0.5 5m` ou `./chaos/chaos.sh latency 800 0.1 10m`.

## Como funciona por dentro

### Arquitetura

```mermaid
flowchart LR
    LG[loadgen<br/>20 req/s] --> API[checkout-api<br/>:8080]
    YOU([você]) -- "chaos.sh<br/>127.0.0.1:8081" --> API
    API -- /metrics --> P[Prometheus<br/>regras de SLO]
    P --> AM[Alertmanager]
    AM -- critical --> PG[alert-sink<br/>PAGE]
    AM -- warning --> TK[alert-sink<br/>TICKET]
    P --> G[Grafana<br/>painel de SLO]
```

| Componente | Papel |
|---|---|
| `checkout-api` (Go) | Serviço instrumentado: métricas RED, histograma alinhado ao SLO, `X-Request-ID` nos logs, injeção de falhas numa porta separada |
| `loadgen` (Go) | Tráfego constante, para que os SLIs tenham dados |
| Prometheus | Regras de gravação (SLIs em 8 janelas) e alertas multiwindow, multi-burn-rate |
| Alertmanager | Separa **page** (critical) de **ticket** (warning) e inibe o ticket quando já há page do mesmo SLO |
| `alert-sink` (Go) | Faz o papel do pager e da fila de tickets: imprime cada alerta com o link do runbook |
| Grafana | Painel provisionado: SLO de 30 dias, error budget restante, burn rate, latência e chaos ativo |
| `labtool` (Go) | Healthcheck dos containers e gerador do histórico do `make warmup` |

Os serviços em Go usam **só a biblioteca padrão**, inclusive o formato de métricas do Prometheus.

### SLOs

| SLO | SLI | Meta (30 dias) |
|---|---|---|
| Disponibilidade | requisições sem 5xx / todas | 99,5% |
| Latência | requisições em até 300 ms / todas | 99% |

A justificativa, os alertas e a **política de error budget** (o que acontece quando o budget acaba) estão no [documento de SLO](docs/slo.md).

### Alertas testados antes do incidente

As regras de SLO têm **testes unitários** com `promtool test rules`, que simulam cinco cenários de tráfego:

| Cenário | O que o teste garante |
|---|---|
| Saudável | nenhum alerta; SLI em 0 mesmo sem nenhum 5xx (sem buraco de "No data") |
| 20% de erros | page em 10 min; ticket ainda pendente nesse momento |
| 2% de erros | ticket sim, page não |
| Tudo 200, mas lento | só o SLO de latência dispara |
| Métrica sumiu | `CheckoutSLIMissing` avisa que os alertas estão cegos |

As regras são **geradas** por [`scripts/gen-slo-rules.py`](scripts/gen-slo-rules.py), e o `make check` falha se o YAML divergir do gerado ([ADR 0002](docs/adr/0002-regras-geradas-por-script.md)).

### Estrutura

```
cmd/                 checkout-api, loadgen, alert-sink, labtool
internal/            métricas (formato Prometheus) e injetor de chaos
prometheus/          configuração, regras geradas e testes
alertmanager/        roteamento page/ticket e inibição
grafana/             datasource e painel provisionados
runbooks/            um arquivo por alerta (linkado em runbook_url)
chaos/               chaos.sh, os experimentos e um resultado de referência
postmortems/         template sem culpados
scripts/             doctor, status, warmup, worksheet e o gerador de regras
docs/                documento de SLO, desafios, solução de problemas e ADRs
results/             suas anotações (criada pelo make worksheet, fora do git)
```

### Decisões

- [ADR 0001: alertar por burn rate do SLO, não por limiar de erro](docs/adr/0001-alertas-por-burn-rate.md)
- [ADR 0002: gerar as regras de SLO por script](docs/adr/0002-regras-geradas-por-script.md)
- [ADR 0003: injeção de falhas numa porta separada](docs/adr/0003-porta-de-admin-separada.md)

## Problemas?

Veja a [solução de problemas](docs/troubleshooting.md). Se não resolver, abra uma issue com a saída de `make doctor` e `make status`.

## Contribuindo

Experimentos novos e resultados observados (principalmente quando a previsão erra) são bem-vindos. Veja o [CONTRIBUTING](CONTRIBUTING.md).

## Referências

- Google, *Site Reliability Engineering* (2016), cap. 4 (SLOs) e cap. 6 (monitoramento)
- Google, *The Site Reliability Workbook* (2018), cap. 2 (implementando SLOs) e cap. 5 (alertas sobre SLOs)
- Principles of Chaos Engineering: https://principlesofchaos.org

## Licença

MIT
