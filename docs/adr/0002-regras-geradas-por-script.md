# ADR 0002: gerar as regras de SLO por script

- **Status:** aceita
- **Data:** 2026-12

## Contexto

Dois SLOs × oito janelas × quatro limiares geram centenas de linhas de PromQL quase idênticas. Um `5m` trocado por `30m` numa única linha deixa um alerta mudo, e ninguém percebe até o dia do incidente.

Ferramentas como Sloth e Pyrra resolvem isso, mas adicionam uma dependência e escondem justamente o que este laboratório quer mostrar: como as regras são montadas.

## Decisão

- `scripts/gen-slo-rules.py` é a fonte da verdade (SLOs, metas, janelas e políticas).
- Os YAMLs gerados **são commitados**, para que qualquer pessoa leia as regras sem rodar nada.
- O `make check` roda `make rules-check`, que regenera e falha se houver diferença. Assim, ninguém edita o YAML à mão por engano.
- Os testes (`prometheus/tests/slo_test.yml`) são escritos à mão, independentes do gerador. Se o gerador tiver um bug, o teste pega.

## Consequências

- Adicionar um SLO novo é acrescentar uma entrada no dicionário `SLOS`.
- Em produção, faria sentido avaliar o Sloth ou o Pyrra. A troca é simples, porque o formato das regras é o mesmo.
