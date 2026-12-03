#!/usr/bin/env python3
"""Gera as regras de gravação e de alerta dos SLOs da checkout-api.

Escrever à mão oito janelas x dois SLOs x quatro limiares de burn rate é um
convite a erro de digitação. Este script é a fonte da verdade; o `make check`
roda `make rules-check`, que falha se os arquivos estiverem diferentes.

Alertas no modelo "multiwindow, multi-burn-rate" do SRE Workbook (Google),
capítulo 5: cada condição exige uma janela longa (o problema é sério) e uma
curta (o problema ainda está acontecendo).
"""
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
RULES = ROOT / "prometheus" / "rules"
RUNBOOK = "https://github.com/and3510/sre-observability-lab/blob/main/runbooks"
SELECTOR = 'job="checkout-api",route="/api/checkout"'
WINDOWS = ["5m", "30m", "1h", "2h", "6h", "1d", "3d", "30d"]

SLOS = {
    "availability": {
        "title": "Disponibilidade",
        "target": "0.995",  # 99,5% das requisições sem 5xx em 30 dias
        "sli": (
            f'(sum(rate(http_requests_total{{{SELECTOR},code=~"5.."}}[{{w}}])) or vector(0))\n'
            f"/\n"
            f"sum(rate(http_requests_total{{{SELECTOR}}}[{{w}}]))"
        ),
    },
    "latency": {
        "title": "Latência",
        "target": "0.99",  # 99% das requisições em até 300 ms em 30 dias
        "sli": (
            f"1 - (\n"
            f'  sum(rate(http_request_duration_seconds_bucket{{{SELECTOR},le="0.3"}}[{{w}}]))\n'
            f"  /\n"
            f"  sum(rate(http_request_duration_seconds_count{{{SELECTOR}}}[{{w}}]))\n"
            f")"
        ),
    },
}

# (nome, severidade, for, [(fator, janela longa, janela curta), ...])
POLICIES = [
    ("BudgetBurnFast", "critical", "2m", [(14.4, "1h", "5m"), (6, "6h", "30m")]),
    ("BudgetBurnSlow", "warning", "15m", [(3, "1d", "2h"), (1, "3d", "6h")]),
]

HEADER = "# GERADO por scripts/gen-slo-rules.py. Não edite à mão: rode `make rules-gen`.\n"


def indent(text: str, n: int) -> str:
    pad = " " * n
    return "\n".join(pad + line for line in text.splitlines())


def recording() -> str:
    out = [HEADER, "groups:"]
    for slo, cfg in SLOS.items():
        out += [f"  - name: slo-checkout-{slo}", "    interval: 30s", "    rules:"]
        for w in WINDOWS:
            out += [
                f"      - record: slo:checkout_{slo}:error_ratio_rate{w}",
                "        expr: |",
                indent(cfg["sli"].replace("{w}", w), 10),
            ]
        out += [
            "      # Fração do error budget de 30 dias que resta: 1 = intacto, 0 = esgotado, < 0 = estourado.",
            f"      - record: slo:checkout_{slo}:error_budget_remaining",
            f"        expr: 1 - (slo:checkout_{slo}:error_ratio_rate30d / (1 - {cfg['target']}))",
        ]
    return "\n".join(out) + "\n"


def alerts() -> str:
    out = [HEADER, "groups:", "  - name: slo-checkout-alerts", "    rules:"]
    for slo, cfg in SLOS.items():
        camel = slo.capitalize()
        budget = f"(1 - {cfg['target']})"
        for name, severity, for_, conds in POLICIES:
            parts = []
            for factor, long_w, short_w in conds:
                parts.append(
                    f"(\n"
                    f"  slo:checkout_{slo}:error_ratio_rate{long_w} > ({factor} * {budget})\n"
                    f"  and\n"
                    f"  slo:checkout_{slo}:error_ratio_rate{short_w} > ({factor} * {budget})\n"
                    f")"
                )
            factors = " ou ".join(f"{f}x" for f, _, _ in conds)
            alert = f"Checkout{camel}{name}"
            out += [
                f"      - alert: {alert}",
                "        expr: |",
                indent("\nor\n".join(parts), 10),
                f"        for: {for_}",
                "        labels:",
                f"          severity: {severity}",
                f"          slo: checkout-{slo}",
                "        annotations:",
                f'          summary: "{cfg["title"]} do checkout queimando o error budget a {factors} o ritmo sustentável"',
                f'          runbook_url: "{RUNBOOK}/{alert}.md"',
            ]
    out += [
        "      # Sem dados, todos os alertas acima ficam mudos. Esse aqui avisa.",
        "      - alert: CheckoutSLIMissing",
        f"        expr: absent(http_requests_total{{{SELECTOR}}})",
        "        for: 5m",
        "        labels:",
        "          severity: warning",
        "          slo: checkout-availability",
        "        annotations:",
        '          summary: "Nenhuma métrica de requisição da checkout-api: os alertas de SLO estão cegos"',
        f'          runbook_url: "{RUNBOOK}/CheckoutSLIMissing.md"',
    ]
    return "\n".join(out) + "\n"


if __name__ == "__main__":
    RULES.mkdir(parents=True, exist_ok=True)
    (RULES / "slo-recording.yml").write_text(recording(), encoding="utf-8")
    (RULES / "slo-alerts.yml").write_text(alerts(), encoding="utf-8")
    print("regras geradas em", RULES.relative_to(ROOT))
