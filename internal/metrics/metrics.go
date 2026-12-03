// Package metrics implementa contadores, gauges e histogramas mínimos no
// formato de texto do Prometheus, só com a biblioteca padrão.
package metrics

import (
	"fmt"
	"io"
	"sort"
	"strconv"
	"strings"
	"sync"
)

// Registry guarda as métricas e as escreve em ordem determinística.
type Registry struct {
	mu      sync.Mutex
	metrics []writer
}

type writer interface{ write(*strings.Builder) }

func (r *Registry) add(w writer) {
	r.mu.Lock()
	r.metrics = append(r.metrics, w)
	r.mu.Unlock()
}

// WriteTo escreve todas as métricas no formato de exposição 0.0.4.
func (r *Registry) WriteTo(w io.Writer) (int64, error) {
	r.mu.Lock()
	ms := append([]writer(nil), r.metrics...)
	r.mu.Unlock()
	var b strings.Builder
	for _, m := range ms {
		m.write(&b)
	}
	n, err := io.WriteString(w, b.String())
	return int64(n), err
}

// ---------------------------------------------------------------- Counter

type CounterVec struct {
	name, help string
	labels     []string
	mu         sync.Mutex
	values     map[string]float64
}

func (r *Registry) NewCounterVec(name, help string, labels ...string) *CounterVec {
	c := &CounterVec{name: name, help: help, labels: labels, values: map[string]float64{}}
	r.add(c)
	return c
}

func (c *CounterVec) Inc(values ...string) { c.Add(1, values...) }

func (c *CounterVec) Add(v float64, values ...string) {
	k := key(values)
	c.mu.Lock()
	c.values[k] += v
	c.mu.Unlock()
}

func (c *CounterVec) write(b *strings.Builder) {
	header(b, c.name, c.help, "counter")
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, k := range sortedKeys(c.values) {
		sample(b, c.name, render(c.labels, split(k), "", ""), c.values[k])
	}
}

// ---------------------------------------------------------------- Gauge

type Gauge struct {
	name, help string
	labels     string
	fn         func() float64
}

// NewGaugeFunc registra um gauge cujo valor é lido na hora do scrape.
// constLabels são pares nome, valor fixos (ex: "version", "v1.0.0").
func (r *Registry) NewGaugeFunc(name, help string, fn func() float64, constLabels ...string) {
	var names, values []string
	for i := 0; i+1 < len(constLabels); i += 2 {
		names, values = append(names, constLabels[i]), append(values, constLabels[i+1])
	}
	r.add(&Gauge{name: name, help: help, labels: render(names, values, "", ""), fn: fn})
}

func (g *Gauge) write(b *strings.Builder) {
	header(b, g.name, g.help, "gauge")
	sample(b, g.name, g.labels, g.fn())
}

// ---------------------------------------------------------------- Histogram

type HistogramVec struct {
	name, help string
	labels     []string
	buckets    []float64
	mu         sync.Mutex
	series     map[string]*hist
}

type hist struct {
	counts []uint64 // cumulativo por bucket
	count  uint64
	sum    float64
}

func (r *Registry) NewHistogramVec(name, help string, buckets []float64, labels ...string) *HistogramVec {
	bs := append([]float64(nil), buckets...)
	sort.Float64s(bs)
	h := &HistogramVec{name: name, help: help, labels: labels, buckets: bs, series: map[string]*hist{}}
	r.add(h)
	return h
}

func (h *HistogramVec) Observe(v float64, values ...string) {
	k := key(values)
	h.mu.Lock()
	defer h.mu.Unlock()
	s, ok := h.series[k]
	if !ok {
		s = &hist{counts: make([]uint64, len(h.buckets))}
		h.series[k] = s
	}
	for i, ub := range h.buckets {
		if v <= ub {
			s.counts[i]++
		}
	}
	s.count++
	s.sum += v
}

func (h *HistogramVec) write(b *strings.Builder) {
	header(b, h.name, h.help, "histogram")
	h.mu.Lock()
	defer h.mu.Unlock()
	keys := make([]string, 0, len(h.series))
	for k := range h.series {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		s, vals := h.series[k], split(k)
		for i, ub := range h.buckets {
			sample(b, h.name+"_bucket", render(h.labels, vals, "le", formatFloat(ub)), float64(s.counts[i]))
		}
		sample(b, h.name+"_bucket", render(h.labels, vals, "le", "+Inf"), float64(s.count))
		sample(b, h.name+"_sum", render(h.labels, vals, "", ""), s.sum)
		sample(b, h.name+"_count", render(h.labels, vals, "", ""), float64(s.count))
	}
}

// ---------------------------------------------------------------- helpers

const sep = "\xff"

func key(values []string) string   { return strings.Join(values, sep) }
func split(k string) []string      { return strings.Split(k, sep) }
func formatFloat(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) }
func escape(s string) string       { return strings.NewReplacer(`\`, `\\`, `"`, `\"`, "\n", `\n`).Replace(s) }
func header(b *strings.Builder, name, help, typ string) {
	fmt.Fprintf(b, "# HELP %s %s\n# TYPE %s %s\n", name, help, name, typ)
}

func sample(b *strings.Builder, name, labels string, v float64) {
	b.WriteString(name)
	b.WriteString(labels)
	b.WriteByte(' ')
	b.WriteString(formatFloat(v))
	b.WriteByte('\n')
}

func render(names, values []string, extraName, extraValue string) string {
	var parts []string
	for i, n := range names {
		if i < len(values) {
			parts = append(parts, n+`="`+escape(values[i])+`"`)
		}
	}
	if extraName != "" {
		parts = append(parts, extraName+`="`+extraValue+`"`)
	}
	if len(parts) == 0 {
		return ""
	}
	return "{" + strings.Join(parts, ",") + "}"
}

func sortedKeys(m map[string]float64) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
