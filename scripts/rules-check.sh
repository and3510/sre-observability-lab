#!/usr/bin/env bash
# Falha se as regras em prometheus/rules/ foram editadas à mão ou estão
# desatualizadas em relação a scripts/gen-slo-rules.py (ADR 0002).
set -euo pipefail
cd "$(dirname "$0")/.."

before=$(mktemp -d)
trap 'rm -rf "$before"' EXIT
cp prometheus/rules/*.yml "$before/"
python3 scripts/gen-slo-rules.py >/dev/null

if ! diff -ru "$before" prometheus/rules/; then
  echo "As regras não batiam com o gerador. Os arquivos foram regenerados: confira o diff acima."
  exit 1
fi
echo "Regras em dia com o gerador."
