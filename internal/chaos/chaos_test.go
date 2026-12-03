package chaos

import (
	"testing"
	"time"
)

func TestDecideUsesRates(t *testing.T) {
	roll := 0.15
	inj := New(func() float64 { return roll }, nil)
	if _, err := inj.Set(Config{ErrorRate: 0.2, LatencyMs: 500}); err != nil {
		t.Fatal(err)
	}
	fail, delay := inj.Decide()
	if !fail || delay != 500*time.Millisecond {
		t.Errorf("sorteio 0.15 com error_rate 0.2: fail=%v delay=%v", fail, delay)
	}
	roll = 0.5
	if fail, _ := inj.Decide(); fail {
		t.Error("sorteio 0.5 não deveria falhar com error_rate 0.2")
	}
}

func TestLatencyRateDefaultsToAll(t *testing.T) {
	inj := New(func() float64 { return 0.99 }, nil)
	st, _ := inj.Set(Config{LatencyMs: 100})
	if st.LatencyRate != 1 {
		t.Errorf("latency_rate padrão = %v, esperado 1", st.LatencyRate)
	}
}

func TestExpires(t *testing.T) {
	now := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	inj := New(func() float64 { return 0 }, func() time.Time { return now })
	inj.Set(Config{ErrorRate: 1, Duration: "10m"})
	if fail, _ := inj.Decide(); !fail {
		t.Fatal("deveria falhar dentro da janela")
	}
	now = now.Add(11 * time.Minute)
	if fail, _ := inj.Decide(); fail {
		t.Error("chaos deveria ter expirado")
	}
	if inj.Current().ErrorRate != 0 {
		t.Error("estado expirado deveria aparecer zerado")
	}
}

func TestValidate(t *testing.T) {
	bad := []Config{
		{ErrorRate: 1.5},
		{ErrorRate: -0.1},
		{LatencyRate: 2},
		{LatencyMs: -1},
		{LatencyMs: 60000},
		{Duration: "dez minutos"},
		{Duration: "-5m"},
	}
	for _, c := range bad {
		if c.Validate() == nil {
			t.Errorf("esperava erro para %+v", c)
		}
	}
	if _, err := ParseConfig([]byte(`{"error_rate":0.2,"duration":"5m"}`)); err != nil {
		t.Errorf("config válida rejeitada: %v", err)
	}
	if _, err := ParseConfig([]byte(`{`)); err == nil {
		t.Error("JSON quebrado deveria dar erro")
	}
}
