package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestProbe(t *testing.T) {
	ok := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {}))
	defer ok.Close()
	if err := probe(ok.URL); err != nil {
		t.Fatalf("probe em servidor saudável: %v", err)
	}

	bad := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer bad.Close()
	if err := probe(bad.URL); err == nil {
		t.Fatal("probe deveria falhar com 503")
	}
}

func TestHistory(t *testing.T) {
	var b strings.Builder
	writeHistory(&b, historyConfig{Minutes: 1, EndMs: 1_000_000, RPS: 20})
	out := b.String()
	lines := strings.Split(strings.TrimSpace(out), "\n")

	if lines[len(lines)-1] != "# EOF" {
		t.Fatalf("OpenMetrics precisa terminar com # EOF, terminou com %q", lines[len(lines)-1])
	}
	// 1 minuto a cada 15 s = 5 amostras por série (incluindo as duas pontas).
	// Séries: requests, 10 buckets, sum, count, up = 14.
	if got, want := len(lines)-1, 14*5; got != want {
		t.Fatalf("linhas = %d, esperado %d", got, want)
	}
	for _, want := range []string{
		`http_requests_total{job="checkout-api",instance="checkout-api:8080",route="/api/checkout",method="GET",code="200"} 0 940.000`,
		`http_requests_total{job="checkout-api",instance="checkout-api:8080",route="/api/checkout",method="GET",code="200"} 1200 1000.000`,
		`http_request_duration_seconds_bucket{job="checkout-api",instance="checkout-api:8080",route="/api/checkout",method="GET",le="0.3"} 1200 1000.000`,
		`http_request_duration_seconds_bucket{job="checkout-api",instance="checkout-api:8080",route="/api/checkout",method="GET",le="0.05"} 600 1000.000`,
	} {
		if !strings.Contains(out, want+"\n") {
			t.Errorf("faltou a linha:\n  %s", want)
		}
	}
	if strings.Contains(out, `code="5`) {
		t.Error("o histórico de aquecimento deve ser saudável (sem 5xx)")
	}
}
