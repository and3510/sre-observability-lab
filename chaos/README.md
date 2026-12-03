# Chaos engineering no laboratório

Experimento de chaos não é "quebrar coisas para ver o que acontece". É **testar uma hipótese** sobre o sistema, com previsão escrita antes, rollback pronto e condição para abortar.

Cada experimento em [`experiments/`](experiments) segue o mesmo formato:

1. **Estado estável:** como o sistema se parece quando está saudável.
2. **Hipótese e previsão:** o que deve acontecer, com números calculados antes.
3. **Rollback e condições para abortar.**
4. **Resultado observado:** preenchido durante o game day, comparado com a previsão.

Não preencha os arquivos daqui: `make worksheet EXP=01` cria uma cópia em `results/`, que fica fora do git. `make postmortem` faz o mesmo com o template de postmortem. Para comparar, há um [exemplo preenchido](exemplos/01-resultado.md) com dados reais.

Uma previsão errada não é fracasso: é exatamente o que o experimento existe para revelar.

O `chaos.sh` registra cada injeção em `chaos/journal.log` (fora do git), o que facilita montar a linha do tempo do postmortem.

## Por que as previsões dependem da "idade" do laboratório

Uma janela `rate(...[3d])` num Prometheus com 1 hora de dados enxerga só essa 1 hora. No laboratório, as janelas longas ficam "encurtadas" e os alertas disparam **mais cedo** do que disparariam num sistema com semanas de histórico. Cada experimento declara o histórico que pressupõe e mostra a conta. Se o resultado divergir, refaça a conta com o histórico real antes de concluir que o alerta está errado.

Para não ter que esperar, `make warmup` importa minutos de tráfego saudável **antes** do primeiro dado real (com `promtool tsdb create-blocks-from openmetrics`). `make status` mostra o histórico atual e quais experimentos estão com as previsões valendo.
