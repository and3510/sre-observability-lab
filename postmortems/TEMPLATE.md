# Postmortem: <título curto do incidente>

> **Sem culpados.** O objetivo é entender como o sistema permitiu a falha, não quem errou. Se a resposta for "alguém deveria ter prestado mais atenção", a análise ainda não terminou.

| | |
|---|---|
| **Data** | AAAA-MM-DD |
| **Duração do impacto** | hh:mm |
| **Severidade** | page / ticket |
| **SLO afetado** | checkout-availability / checkout-latency |
| **Budget consumido** | __% do budget mensal |
| **Autor(es)** | |
| **Status** | rascunho / revisado / ações concluídas |

## Resumo

Duas ou três frases para quem não é técnico: o que os usuários sentiram, por quanto tempo e se já está resolvido.

## Impacto

- Requisições afetadas: (consulta usada: `sum(increase(http_requests_total{route="/api/checkout",code=~"5.."}[<duração>]))`)
- Usuários ou clientes afetados:
- Budget antes → depois: __% → __%

## Linha do tempo (UTC)

| Horário | Evento |
|---|---|
| | Início do impacto (primeiro erro nos logs ou nas métricas) |
| | Detecção: alerta recebido |
| | Primeira ação de mitigação |
| | Mitigado (SLI de volta abaixo do limiar) |
| | Resolvido |

**Tempo até detectar:** __ min · **Tempo até mitigar:** __ min

## Causa raiz e fatores contribuintes

Use os "5 porquês" até chegar em algo que dá para mudar no sistema ou no processo:

1. Por que os pagamentos falharam?
2. Por quê?
3. ...

## O que funcionou

## O que não funcionou

## Onde tivemos sorte

## Ações

| Ação | Tipo (prevenir / detectar / mitigar) | Dono | Prazo | Issue |
|---|---|---|---|---|
| | | | | |
