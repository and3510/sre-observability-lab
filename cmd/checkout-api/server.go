package main

import (
	crand "crypto/rand"
	"encoding/hex"
	"encoding/json"
	"io"
	"log/slog"
	"math/rand/v2"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/and3510/sre-observability-lab/internal/chaos"
	"github.com/and3510/sre-observability-lab/internal/metrics"
)

// Buckets alinhados ao SLO: 0.3 precisa existir, porque o SLI de latência
// conta as requisições com le="0.3".
var latencyBuckets = []float64{0.025, 0.05, 0.1, 0.2, 0.3, 0.5, 1, 2.5, 5}

const slowThreshold = 300 * time.Millisecond

type server struct {
	log      *slog.Logger
	reg      *metrics.Registry
	chaos    *chaos.Injector
	requests *metrics.CounterVec
	duration *metrics.HistogramVec
	work     func() time.Duration // tempo de "trabalho" simulado por requisição
	sleep    func(time.Duration)
}

func newServer(log *slog.Logger, inj *chaos.Injector, version string) *server {
	reg := &metrics.Registry{}
	s := &server{
		log:   log,
		reg:   reg,
		chaos: inj,
		requests: reg.NewCounterVec("http_requests_total",
			"Requisições HTTP atendidas, por rota, método e código.", "route", "method", "code"),
		duration: reg.NewHistogramVec("http_request_duration_seconds",
			"Duração das requisições HTTP.", latencyBuckets, "route", "method"),
		// Trabalho "normal": entre 20 e 80 ms.
		work:  func() time.Duration { return time.Duration(20+rand.IntN(60)) * time.Millisecond },
		sleep: time.Sleep,
	}
	reg.NewGaugeFunc("chaos_error_rate", "Fração de erros injetados agora (0 = desligado).",
		func() float64 { return inj.Current().ErrorRate })
	reg.NewGaugeFunc("chaos_latency_seconds", "Atraso injetado agora, em segundos.",
		func() float64 { return float64(inj.Current().LatencyMs) / 1000 })
	reg.NewGaugeFunc("build_info", "Versão em execução.",
		func() float64 { return 1 }, "service", "checkout-api", "version", version)
	return s
}

// publicRoutes é o que fica exposto: API, métricas e saúde.
func (s *server) publicRoutes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/checkout", s.checkout)
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) { io.WriteString(w, "ok\n") })
	mux.HandleFunc("GET /metrics", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
		s.reg.WriteTo(w)
	})
	return s.instrument(mux)
}

// adminRoutes fica em outra porta, que não deve ser exposta fora do host:
// quem alcança o admin consegue derrubar o serviço.
func (s *server) adminRoutes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /chaos", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, s.chaos.Current())
	})
	mux.HandleFunc("PUT /chaos", func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(io.LimitReader(r.Body, 4096))
		cfg, err := chaos.ParseConfig(body)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		st, _ := s.chaos.Set(cfg)
		s.log.Warn("chaos ativado", "error_rate", st.ErrorRate, "latency_ms", st.LatencyMs,
			"latency_rate", st.LatencyRate, "until", st.Until)
		writeJSON(w, http.StatusOK, st)
	})
	mux.HandleFunc("DELETE /chaos", func(w http.ResponseWriter, _ *http.Request) {
		s.chaos.Reset()
		s.log.Warn("chaos desligado")
		w.WriteHeader(http.StatusNoContent)
	})
	return mux
}

func (s *server) checkout(w http.ResponseWriter, _ *http.Request) {
	fail, delay := s.chaos.Decide()
	s.sleep(s.work() + delay)
	if fail {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "pagamento indisponível"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "aprovado"})
}

// instrument mede cada requisição e propaga um X-Request-ID para correlacionar
// logs entre serviços.
func (s *server) instrument(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		id := r.Header.Get("X-Request-ID")
		if id == "" || len(id) > 64 {
			id = newRequestID()
		}
		w.Header().Set("X-Request-ID", id)
		rec := &statusRecorder{ResponseWriter: w, code: http.StatusOK}
		next.ServeHTTP(rec, r)

		// Usar o padrão da rota (e não o caminho bruto) evita explosão de
		// cardinalidade: /api/checkout?x=1 e /qualquer-coisa não viram séries novas.
		route := r.Pattern
		if route == "" {
			route = "unmatched"
		} else if _, after, ok := strings.Cut(route, " "); ok {
			route = after // "GET /api/checkout" -> "/api/checkout"
		}
		elapsed := time.Since(start)
		code := strconv.Itoa(rec.code)
		s.requests.Inc(route, r.Method, code)
		s.duration.Observe(elapsed.Seconds(), route, r.Method)

		// Só erros e requisições lentas vão para o log: é o que alguém vai procurar.
		if rec.code >= 500 || elapsed > slowThreshold {
			s.log.Warn("requisição com problema", "request_id", id, "route", route,
				"code", rec.code, "duration_ms", elapsed.Milliseconds())
		}
	})
}

type statusRecorder struct {
	http.ResponseWriter
	code int
}

func (r *statusRecorder) WriteHeader(code int) {
	r.code = code
	r.ResponseWriter.WriteHeader(code)
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

func newRequestID() string {
	b := make([]byte, 8)
	crand.Read(b)
	return hex.EncodeToString(b)
}
