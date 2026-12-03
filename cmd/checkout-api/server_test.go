package main

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/and3510/sre-observability-lab/internal/chaos"
)

func testServer(roll float64) *server {
	s := newServer(slog.New(slog.NewTextHandler(io.Discard, nil)), chaos.New(func() float64 { return roll }, nil), "test")
	s.work = func() time.Duration { return 0 }
	s.sleep = func(time.Duration) {}
	return s
}

func do(h http.Handler, method, path, body string, hdr map[string]string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestCheckoutAndMetrics(t *testing.T) {
	s := testServer(0.5)
	pub := s.publicRoutes()

	if rec := do(pub, "GET", "/api/checkout", "", nil); rec.Code != 200 {
		t.Fatalf("checkout sem chaos = %d", rec.Code)
	}
	do(pub, "GET", "/nao-existe/123", "", nil)

	out := do(pub, "GET", "/metrics", "", nil).Body.String()
	for _, want := range []string{
		`http_requests_total{route="/api/checkout",method="GET",code="200"} 1`,
		// caminho desconhecido não vira série própria (cardinalidade controlada)
		`http_requests_total{route="unmatched",method="GET",code="404"} 1`,
		`http_request_duration_seconds_bucket{route="/api/checkout",method="GET",le="0.3"} 1`,
		`build_info{service="checkout-api",version="test"} 1`,
		"chaos_error_rate 0",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("faltou %q em:\n%s", want, out)
		}
	}
	if strings.Contains(out, "nao-existe") {
		t.Error("caminho bruto vazou para os rótulos")
	}
}

func TestChaosViaAdmin(t *testing.T) {
	s := testServer(0.1) // sorteio fixo abaixo de 0.2: toda requisição falha
	pub, adm := s.publicRoutes(), s.adminRoutes()

	if rec := do(adm, "PUT", "/chaos", `{"error_rate":2}`, nil); rec.Code != 400 {
		t.Errorf("config inválida aceita: %d", rec.Code)
	}
	if rec := do(adm, "PUT", "/chaos", `{"error_rate":0.2,"duration":"5m"}`, nil); rec.Code != 200 {
		t.Fatalf("PUT /chaos = %d: %s", rec.Code, rec.Body)
	}
	if rec := do(pub, "GET", "/api/checkout", "", nil); rec.Code != 503 {
		t.Errorf("com chaos ativo esperava 503, veio %d", rec.Code)
	}
	if !strings.Contains(do(adm, "GET", "/chaos", "", nil).Body.String(), `"error_rate":0.2`) {
		t.Error("GET /chaos não mostra o estado atual")
	}
	do(adm, "DELETE", "/chaos", "", nil)
	if rec := do(pub, "GET", "/api/checkout", "", nil); rec.Code != 200 {
		t.Errorf("depois do reset esperava 200, veio %d", rec.Code)
	}
	// O admin não pode estar na porta pública.
	if rec := do(pub, "PUT", "/chaos", `{"error_rate":1}`, nil); rec.Code != 404 && rec.Code != 405 {
		t.Errorf("admin acessível pela porta pública: %d", rec.Code)
	}
}

func TestRequestIDPropagation(t *testing.T) {
	pub := testServer(0.5).publicRoutes()
	if got := do(pub, "GET", "/healthz", "", map[string]string{"X-Request-ID": "abc123"}).Header().Get("X-Request-ID"); got != "abc123" {
		t.Errorf("X-Request-ID recebido não foi propagado: %q", got)
	}
	if got := do(pub, "GET", "/healthz", "", nil).Header().Get("X-Request-ID"); len(got) != 16 {
		t.Errorf("X-Request-ID gerado inválido: %q", got)
	}
}
