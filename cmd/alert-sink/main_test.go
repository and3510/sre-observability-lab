package main

import (
	"bytes"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHandlerFormatsAlerts(t *testing.T) {
	var buf bytes.Buffer
	h := handler("page", log.New(&buf, "", 0))
	body := `{"status":"firing","alerts":[{"status":"firing",
		"labels":{"alertname":"CheckoutAvailabilityBudgetBurnFast","slo":"checkout-availability","severity":"critical"},
		"annotations":{"summary":"Queimando o error budget 14x","runbook_url":"runbooks/x.md"}}]}`
	rec := httptest.NewRecorder()
	h(rec, httptest.NewRequest(http.MethodPost, "/page", strings.NewReader(body)))

	if rec.Code != 200 {
		t.Fatalf("código %d", rec.Code)
	}
	want := "[PAGE] FIRING   CheckoutAvailabilityBudgetBurnFast {severity=critical, slo=checkout-availability} Queimando o error budget 14x | runbook: runbooks/x.md"
	if strings.TrimSpace(buf.String()) != want {
		t.Errorf("linha:\n%q\nesperado:\n%q", strings.TrimSpace(buf.String()), want)
	}

	rec = httptest.NewRecorder()
	h(rec, httptest.NewRequest(http.MethodPost, "/page", strings.NewReader("{")))
	if rec.Code != http.StatusBadRequest {
		t.Errorf("JSON quebrado deveria dar 400, deu %d", rec.Code)
	}
}
