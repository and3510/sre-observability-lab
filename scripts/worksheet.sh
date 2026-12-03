#!/usr/bin/env bash
# Copia um experimento (ou o template de postmortem) para results/, que fica
# fora do git. É lá que você anota o que observou.
#   make worksheet EXP=01
#   make postmortem
set -euo pipefail
cd "$(dirname "$0")/.."

case "${1:-}" in
  postmortem) src=postmortems/TEMPLATE.md; name=postmortem.md ;;
  [0-9][0-9])
    src=$(find chaos/experiments -maxdepth 1 -name "$1-*.md" | head -1)
    [[ -n "$src" ]] || { echo "experimento $1 não existe. Opções:"; ls chaos/experiments; exit 1; }
    name=$(basename "$src") ;;
  *) echo "uso: make worksheet EXP=01 | make postmortem"; exit 1 ;;
esac

mkdir -p results
dest="results/$(date +%Y-%m-%d-%H%M)-$name"
cp "$src" "$dest"
echo "Criado: $dest"
echo "Edite esse arquivo à vontade: a pasta results/ não vai para o git."
