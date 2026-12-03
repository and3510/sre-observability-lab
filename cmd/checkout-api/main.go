// Command checkout-api é um serviço de exemplo instrumentado para o laboratório
// de SRE: expõe métricas RED, propaga X-Request-ID e aceita injeção de falhas.
package main

import (
	"context"
	"errors"
	"flag"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/and3510/sre-observability-lab/internal/chaos"
)

var version = "dev"

func main() {
	addr := flag.String("listen", ":8080", "porta pública (API, /metrics, /healthz)")
	admin := flag.String("admin", "127.0.0.1:8081", "porta de administração (injeção de falhas)")
	flag.Parse()

	log := slog.New(slog.NewJSONHandler(os.Stdout, nil)).With("service", "checkout-api")
	s := newServer(log, chaos.New(nil, nil), version)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	servers := []*http.Server{
		{Addr: *addr, Handler: s.publicRoutes(), ReadHeaderTimeout: 5 * time.Second},
		{Addr: *admin, Handler: s.adminRoutes(), ReadHeaderTimeout: 5 * time.Second},
	}
	errc := make(chan error, len(servers))
	for _, srv := range servers {
		go func() {
			if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
				errc <- err
			}
		}()
	}
	log.Info("checkout-api iniciado", "version", version, "listen", *addr, "admin", *admin)

	select {
	case <-ctx.Done():
	case err := <-errc:
		log.Error("servidor falhou", "err", err)
		os.Exit(1)
	}
	// Desligamento gracioso: termina as requisições em andamento.
	shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	for _, srv := range servers {
		srv.Shutdown(shutdown)
	}
	log.Info("checkout-api encerrado")
}
