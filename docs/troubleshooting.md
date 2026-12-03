# Solução de problemas

Comece sempre por estes dois comandos:

```bash
make doctor   # a máquina tem o que precisa?
make status   # o laboratório está de pé, com histórico, sem chaos esquecido?
```

## O laboratório não sobe

| Sintoma | Causa provável | O que fazer |
|---|---|---|
| `bind: address already in use` | Outra coisa usa a porta 3000, 8080, 8081, 9090 ou 9093 (um Grafana local é comum) | `ss -ltnp \| grep :3000` para achar o processo. Pare o processo ou mude a porta do lado esquerdo em `docker-compose.yml` (ex: `"3001:3000"`) |
| `permission denied ... docker.sock` | Seu usuário não está no grupo `docker` | `sudo usermod -aG docker $USER` e abra uma nova sessão |
| `unknown flag: --wait` ou `docker-compose: command not found` | Compose v1 (antigo) | Instale o plugin Compose v2: o comando é `docker compose`, com espaço |
| Um container fica `unhealthy` e o `make up` aborta | O serviço não respondeu ao healthcheck | `docker compose ps` e `docker compose logs <serviço>` |
| Build falha baixando o `golang` ou o `distroless` | Rede ou proxy | `docker pull golang:1.24-alpine` para ver o erro real. Atrás de proxy, configure o proxy do daemon do Docker |

## O painel está vazio ou estranho

| Sintoma | Causa provável | O que fazer |
|---|---|---|
| "No data" nos primeiros minutos | As regras de gravação ainda não rodaram e as janelas estão vazias | Espere 1 a 2 minutos. O `make up` já espera o primeiro SLI |
| SLO de 30 dias em 100% e budget intacto, mesmo depois de um experimento | O painel está num intervalo de tempo antigo ou o experimento foi muito curto | Confira o seletor de tempo do Grafana (canto superior direito) |
| Budget consumido muito maior que a previsão do experimento | A janela de 30 dias só tem o histórico que existe (veja o [desafio 2](desafios.md#2-quanto-custou-o-incidente)) | É esperado. Compare com a quantidade de falhas, não com a porcentagem |
| Não consigo salvar alterações no painel | O painel é provisionado a partir do arquivo | Use **Save as** para salvar uma cópia |

## O alerta não chegou (ou chegou na hora errada)

Siga o caminho do alerta, um componente por vez:

1. **A métrica chega?** Em http://localhost:9090/targets, o `checkout-api` deve estar `UP`.
2. **O SLI subiu?** No Prometheus, consulte `slo:checkout_availability:error_ratio_rate5m`. Com 20% de erros, deve ficar perto de `0.2`.
3. **A regra avaliou?** Em http://localhost:9090/alerts, o alerta deve passar por `pending` (esperando o `for`) e depois `firing`.
4. **O Alertmanager recebeu?** Em http://localhost:9093, veja se o alerta aparece. Se ele estiver em **Inhibited**, é a regra de inibição (veja o [desafio 1](desafios.md#1-cadê-o-ticket)).
5. **O "pager" recebeu?** `make alerts`. Lembre do `group_wait` de 30 s.

Se o tempo até o alerta não bate com a previsão, quase sempre a causa é o histórico. Rode `make status`, veja quantos minutos o Prometheus tem e refaça a conta do experimento com esse valor.

## Outros

| Sintoma | O que fazer |
|---|---|
| `make warmup` diz que o laboratório já tem histórico | O aquecimento só funciona num laboratório novo: `make fresh && make warmup` |
| `make chaos-*` falha com `Connection refused` | A API não está rodando, ou a porta de admin 8081 não está publicada. Veja `docker compose ps` |
| Esqueci um chaos ligado | `make chaos-reset`. O chaos também expira sozinho no fim da duração pedida |
| Quero recomeçar do zero | `make fresh` (apaga o histórico do Prometheus) |
| Quero liberar tudo | `make down` derruba os containers e apaga o volume. A imagem `sre-observability-lab:local` fica; remova com `docker image rm sre-observability-lab:local` |
| Mac com Apple Silicon ou Linux ARM | Todas as imagens são multi-arquitetura e a API é compilada na própria máquina. Não precisa de nada especial |
