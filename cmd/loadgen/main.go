// Command loadgen gera tráfego constante contra a checkout-api, para que os
// SLIs tenham dados e os experimentos de chaos tenham efeito visível.
package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"sort"
	"sync"
	"syscall"
	"time"
)

type stats struct {
	mu        sync.Mutex
	durations []time.Duration
	errors    int
}

func (s *stats) add(d time.Duration, ok bool) {
	s.mu.Lock()
	s.durations = append(s.durations, d)
	if !ok {
		s.errors++
	}
	s.mu.Unlock()
}

// snapshot devolve o resumo da janela e zera os contadores.
func (s *stats) snapshot() (n, errs int, p50, p99 time.Duration) {
	s.mu.Lock()
	d, errs := s.durations, s.errors
	s.durations, s.errors = nil, 0
	s.mu.Unlock()
	if len(d) == 0 {
		return 0, errs, 0, 0
	}
	sort.Slice(d, func(i, j int) bool { return d[i] < d[j] })
	return len(d), errs, percentile(d, 0.50), percentile(d, 0.99)
}

func percentile(sorted []time.Duration, p float64) time.Duration {
	i := int(float64(len(sorted)-1) * p)
	return sorted[i]
}

func main() {
	target := flag.String("target", "http://localhost:8080/api/checkout", "URL alvo")
	rps := flag.Int("rps", 20, "requisições por segundo")
	every := flag.Duration("report", 15*time.Second, "intervalo do resumo no log")
	flag.Parse()

	log := slog.New(slog.NewJSONHandler(os.Stdout, nil)).With("service", "loadgen")
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	client := &http.Client{Timeout: 10 * time.Second}
	st := &stats{}
	sem := make(chan struct{}, *rps*10) // limita requisições simultâneas se o alvo ficar lento

	tick := time.NewTicker(time.Second / time.Duration(*rps))
	report := time.NewTicker(*every)
	defer tick.Stop()
	defer report.Stop()
	log.Info("loadgen iniciado", "target", *target, "rps", *rps)

	for {
		select {
		case <-ctx.Done():
			return
		case <-report.C:
			n, errs, p50, p99 := st.snapshot()
			rate := 0.0
			if n > 0 {
				rate = float64(errs) / float64(n)
			}
			log.Info("resumo", "requests", n, "errors", errs, "error_rate", fmt.Sprintf("%.3f", rate),
				"p50_ms", p50.Milliseconds(), "p99_ms", p99.Milliseconds())
		case <-tick.C:
			select {
			case sem <- struct{}{}:
			default:
				st.add(0, false) // sem vaga: conta como falha do ponto de vista do cliente
				continue
			}
			go func() {
				defer func() { <-sem }()
				start := time.Now()
				resp, err := client.Get(*target)
				ok := err == nil && resp.StatusCode < 500
				if err == nil {
					resp.Body.Close()
				}
				st.add(time.Since(start), ok)
			}()
		}
	}
}
