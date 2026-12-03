// Package chaos guarda o estado da injeção de falhas da checkout-api.
package chaos

import (
	"encoding/json"
	"errors"
	"fmt"
	"math/rand/v2"
	"sync"
	"time"
)

// Config é o que se pode injetar. Tudo zerado = sem falhas.
type Config struct {
	ErrorRate   float64 `json:"error_rate"`   // fração de respostas 503 (0 a 1)
	LatencyMs   int     `json:"latency_ms"`   // atraso extra
	LatencyRate float64 `json:"latency_rate"` // fração de requisições atrasadas (0 a 1)
	Duration    string  `json:"duration"`     // ex: "10m"; vazio = até reset manual
}

// State é o estado atual, com o prazo de expiração calculado.
type State struct {
	Config
	Until time.Time `json:"until,omitzero"`
}

// Validate impede valores que transformariam o experimento em outra coisa.
func (c Config) Validate() error {
	var errs []error
	if c.ErrorRate < 0 || c.ErrorRate > 1 {
		errs = append(errs, fmt.Errorf("error_rate deve estar entre 0 e 1 (recebido %v)", c.ErrorRate))
	}
	if c.LatencyRate < 0 || c.LatencyRate > 1 {
		errs = append(errs, fmt.Errorf("latency_rate deve estar entre 0 e 1 (recebido %v)", c.LatencyRate))
	}
	if c.LatencyMs < 0 || c.LatencyMs > 30000 {
		errs = append(errs, fmt.Errorf("latency_ms deve estar entre 0 e 30000 (recebido %d)", c.LatencyMs))
	}
	if c.Duration != "" {
		if d, err := time.ParseDuration(c.Duration); err != nil || d <= 0 {
			errs = append(errs, fmt.Errorf("duration inválida %q", c.Duration))
		}
	}
	return errors.Join(errs...)
}

// Injector decide, requisição a requisição, se injeta erro ou atraso.
type Injector struct {
	mu    sync.RWMutex
	state State
	now   func() time.Time
	rand  func() float64
}

// New cria um injetor. Passe rnd e now nil para usar os valores reais;
// nos testes eles são substituídos para tornar o resultado determinístico.
func New(rnd func() float64, now func() time.Time) *Injector {
	if rnd == nil {
		rnd = rand.Float64
	}
	if now == nil {
		now = time.Now
	}
	return &Injector{rand: rnd, now: now}
}

// Set aplica uma nova configuração. Latência sem latency_rate vale para 100%.
func (i *Injector) Set(c Config) (State, error) {
	if err := c.Validate(); err != nil {
		return State{}, err
	}
	if c.LatencyMs > 0 && c.LatencyRate == 0 {
		c.LatencyRate = 1
	}
	s := State{Config: c}
	if c.Duration != "" {
		d, _ := time.ParseDuration(c.Duration)
		s.Until = i.now().Add(d)
	}
	i.mu.Lock()
	i.state = s
	i.mu.Unlock()
	return s, nil
}

func (i *Injector) Reset() { i.mu.Lock(); i.state = State{}; i.mu.Unlock() }

// Current devolve o estado em vigor, já considerando a expiração.
func (i *Injector) Current() State {
	i.mu.RLock()
	s := i.state
	i.mu.RUnlock()
	if !s.Until.IsZero() && i.now().After(s.Until) {
		return State{}
	}
	return s
}

// Decide sorteia o que fazer com uma requisição.
func (i *Injector) Decide() (fail bool, delay time.Duration) {
	s := i.Current()
	if s.LatencyMs > 0 && i.rand() < s.LatencyRate {
		delay = time.Duration(s.LatencyMs) * time.Millisecond
	}
	if s.ErrorRate > 0 && i.rand() < s.ErrorRate {
		fail = true
	}
	return fail, delay
}

// ParseConfig lê o JSON enviado ao endpoint de administração.
func ParseConfig(b []byte) (Config, error) {
	var c Config
	if err := json.Unmarshal(b, &c); err != nil {
		return c, fmt.Errorf("JSON inválido: %w", err)
	}
	return c, c.Validate()
}
