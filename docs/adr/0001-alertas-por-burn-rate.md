# ADR 0001: alertar por burn rate do SLO, não por limiar de erro

- **Status:** aceita
- **Data:** 2026-12

## Contexto

O alerta mais comum é algo como `taxa de erro > 1% por 5 minutos`. Ele tem dois problemas:

1. **Falsos positivos:** um pico de 2 minutos às 3h da manhã acorda alguém sem que nenhum usuário tenha sido afetado de verdade.
2. **Falsos negativos:** 0,8% de erro durante uma semana inteira nunca dispara, mas estoura o SLO de 99,5%.

O limiar não diz nada sobre o que importa: **estamos em risco de quebrar a promessa feita ao usuário?**

## Decisão

Alertar pela velocidade de consumo do error budget, com múltiplas janelas (SRE Workbook, cap. 5):

- **Page** quando o ritmo consome 2% do budget em 1 hora ou 5% em 6 horas.
- **Ticket** quando consome 10% em 1 ou 3 dias.
- Cada condição exige uma janela longa **e** uma curta, para que o alerta pare de disparar logo que o problema acaba.

## Consequências

- O alerta tem significado de negócio: "nesse ritmo, o SLO estoura em X dias".
- São 18 regras de gravação e 5 alertas, em vez de 1 regra. Para não errar na digitação, elas são geradas por script (ADR 0002) e testadas com `promtool test rules`.
- O tempo de detecção depende da intensidade: 100% de erro chega ao page em cerca de 6 minutos (4,3 min de janela mais o `for: 2m`); 2% leva horas. Isso é intencional, e os experimentos de chaos medem esse tempo na prática.
