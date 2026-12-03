# Contribuindo

Contribuições são bem-vindas, principalmente **experimentos novos** e **resultados observados**.

## Propor um experimento

1. Copie um experimento existente em [`chaos/experiments/`](chaos/experiments) e numere o próximo (`04-...md`).
2. Mantenha o formato: pergunta, comando, rollback, pré-requisito de histórico, **previsão com a conta** e condições para abortar. Um experimento sem previsão numérica é só "quebrar para ver".
3. Se precisar de um tipo de falha que o `chaos.sh` ainda não injeta, mude [`internal/chaos`](internal/chaos) com teste.
4. Rode o experimento pelo menos uma vez e diga no PR se a previsão bateu.

## Compartilhar um resultado

Rodou um experimento e a previsão errou? Isso é o mais interessante. Abra uma issue com:

- a saída de `make status` antes de começar;
- a linha do tempo observada (horário do chaos, do page e da resolução);
- a sua hipótese para a diferença.

## Mudar regras de alerta

As regras em `prometheus/rules/` são **geradas**. Altere [`scripts/gen-slo-rules.py`](scripts/gen-slo-rules.py), rode `make rules-gen` e acrescente ou ajuste um cenário em [`prometheus/tests/slo_test.yml`](prometheus/tests/slo_test.yml). O motivo está no [ADR 0002](docs/adr/0002-regras-geradas-por-script.md).

## Antes de abrir o PR

```bash
make check   # lint, testes e validação das regras e configs
```
