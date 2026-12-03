#!/usr/bin/env bash
# Confere se a máquina consegue rodar o laboratório: make doctor
set -uo pipefail
cd "$(dirname "$0")/.." || exit 1
# shellcheck source=scripts/lib.sh
source scripts/lib.sh

errors=0

title "Obrigatório"
if command -v docker >/dev/null; then
  ok "docker $(docker version --format '{{.Client.Version}}' 2>/dev/null)"
else
  fail "docker não encontrado: https://docs.docker.com/get-docker/"; errors=$((errors + 1))
fi

if docker info >/dev/null 2>&1; then
  ok "daemon do Docker acessível"
else
  fail "não consegui falar com o daemon do Docker (ele está rodando? seu usuário está no grupo docker?)"
  errors=$((errors + 1))
fi

if docker compose version >/dev/null 2>&1; then
  ok "docker compose $(docker compose version --short 2>/dev/null)"
else
  fail "docker compose (v2) não encontrado: o 'docker-compose' antigo não serve"; errors=$((errors + 1))
fi

if [[ -n "$(docker compose ps -q --status running 2>/dev/null)" ]]; then
  ok "laboratório já está rodando: pulando a checagem de portas"
else
  for port in 3000 8080 8081 9090 9093; do
    if (exec 3<>"/dev/tcp/127.0.0.1/$port") 2>/dev/null; then
      fail "porta $port ocupada por outro processo (veja com: ss -ltnp | grep :$port)"
      errors=$((errors + 1))
    else
      ok "porta $port livre"
    fi
  done
fi

if [[ -r /proc/meminfo ]]; then
  mem_mb=$(( $(sed -n 's/^MemAvailable: *\([0-9]*\) kB/\1/p' /proc/meminfo) / 1024 ))
  if (( mem_mb >= 1024 )); then
    ok "${mem_mb} MB de RAM disponíveis"
  else
    warn "${mem_mb} MB de RAM disponíveis: o laboratório usa uns 200 MB (mais o build da imagem), pode ficar apertado"
  fi
fi

title "Opcional (só para make check, que roda testes e validações)"
for tool in go python3 git shellcheck; do
  if command -v "$tool" >/dev/null; then ok "$tool"; else warn "$tool não encontrado"; fi
done

echo
if (( errors > 0 )); then
  printf '%s%d problema(s) impedem o laboratório de subir.%s\n' "$RED" "$errors" "$RESET"
  exit 1
fi
printf '%sTudo certo. Próximo passo: make up%s\n' "$GREEN" "$RESET"
