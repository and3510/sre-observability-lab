package metrics

import (
	"strings"
	"testing"
)

func TestHistogramCumulativeBuckets(t *testing.T) {
	r := &Registry{}
	h := r.NewHistogramVec("lat_seconds", "latência", []float64{0.3, 0.1}, "route")
	for _, v := range []float64{0.05, 0.2, 0.3, 1.5} {
		h.Observe(v, "/x")
	}
	var b strings.Builder
	r.WriteTo(&b)
	out := b.String()
	for _, want := range []string{
		"# TYPE lat_seconds histogram",
		`lat_seconds_bucket{route="/x",le="0.1"} 1`,
		`lat_seconds_bucket{route="/x",le="0.3"} 3`, // le é inclusivo: 0.3 entra
		`lat_seconds_bucket{route="/x",le="+Inf"} 4`,
		`lat_seconds_sum{route="/x"} 2.05`,
		`lat_seconds_count{route="/x"} 4`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("faltou %q em:\n%s", want, out)
		}
	}
	if strings.Index(out, `le="0.1"`) > strings.Index(out, `le="0.3"`) {
		t.Error("buckets deveriam sair em ordem crescente")
	}
}

func TestCounterAndGauge(t *testing.T) {
	r := &Registry{}
	c := r.NewCounterVec("reqs_total", "reqs", "code")
	c.Inc("200")
	c.Inc("200")
	c.Add(3, "503")
	r.NewGaugeFunc("info", "info", func() float64 { return 1 }, "version", `v"1"`)

	var b strings.Builder
	r.WriteTo(&b)
	out := b.String()
	for _, want := range []string{
		`reqs_total{code="200"} 2`,
		`reqs_total{code="503"} 3`,
		`info{version="v\"1\""} 1`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("faltou %q em:\n%s", want, out)
		}
	}
}
