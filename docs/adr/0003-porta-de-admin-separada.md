# ADR 0003: injeção de falhas numa porta separada

- **Status:** aceita
- **Data:** 2026-12

## Contexto

A checkout-api aceita comandos para injetar erros e latência. Quem alcança esse endpoint consegue derrubar o serviço. Colocá-lo na mesma porta da API (`/admin/chaos`) dependeria de autenticação e de regras de roteamento para nunca expô-lo por engano.

## Decisão

- A API e o `/metrics` ficam na porta 8080. O chaos fica na **8081**, num `http.ServeMux` separado.
- No `docker-compose.yml`, a 8081 é publicada só em `127.0.0.1`.
- Toda injeção tem validação de limites (taxa entre 0 e 1, latência até 30 s) e pode ter prazo de expiração (`duration`). Um experimento esquecido se desliga sozinho.
- Um teste garante que `PUT /chaos` na porta pública devolve 404/405.

## Consequências

- Num Kubernetes, a porta 8081 não entraria no `Service`. Ela só seria acessível por `kubectl port-forward`, que já exige permissão no cluster.
- O mesmo padrão (porta de administração separada) é usado por Envoy, HAProxy e pelo próprio Prometheus em `--web.enable-admin-api`.
