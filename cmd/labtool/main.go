// Command labtool reúne utilitários do laboratório que precisam rodar dentro
// da imagem distroless (sem shell, sem curl):
//
//	labtool probe http://localhost:8080/healthz
//	    Healthcheck do Docker: sai com 0 se a URL responder 2xx.
//
//	labtool history -minutes 60 -end 1733270400000
//	    Escreve em OpenMetrics o histórico saudável da checkout-api que
//	    terminaria em -end (Unix ms), para ser importado com
//	    `promtool tsdb create-blocks-from openmetrics` (make warmup).
package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

func main() {
	if len(os.Args) < 2 {
		usage()
	}
	switch os.Args[1] {
	case "probe":
		if len(os.Args) != 3 {
			usage()
		}
		if err := probe(os.Args[2]); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	case "history":
		fs := flag.NewFlagSet("history", flag.ExitOnError)
		minutes := fs.Int("minutes", 60, "minutos de histórico")
		end := fs.Int64("end", 0, "fim do histórico em Unix ms (obrigatório)")
		rps := fs.Int("rps", 20, "requisições por segundo simuladas")
		fs.Parse(os.Args[2:])
		if *end <= 0 || *minutes <= 0 || *rps <= 0 {
			fs.Usage()
			os.Exit(2)
		}
		w := bufio.NewWriter(os.Stdout)
		writeHistory(w, historyConfig{Minutes: *minutes, EndMs: *end, RPS: *rps})
		if err := w.Flush(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		usage()
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, "uso: labtool probe <url> | labtool history -minutes N -end <unix ms>")
	os.Exit(2)
}

func probe(url string) error {
	client := &http.Client{Timeout: 3 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	io.Copy(io.Discard, resp.Body)
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return fmt.Errorf("%s respondeu %d", url, resp.StatusCode)
	}
	return nil
}

// historyConfig descreve o tráfego saudável a simular.
type historyConfig struct {
	Minutes int
	EndMs   int64
	RPS     int
}

// scrapeStep é o scrape_interval do prometheus.yml.
const scrapeStep = 15 * time.Second

// Distribuição de latência "normal" da checkout-api (trabalho uniforme entre
// 20 e 80 ms): fração acumulada das requisições em cada bucket.
var bucketShare = []struct {
	le    string
	share float64
}{
	{"0.025", 5.0 / 60}, {"0.05", 30.0 / 60}, {"0.1", 1}, {"0.2", 1}, {"0.3", 1},
	{"0.5", 1}, {"1", 1}, {"2.5", 1}, {"5", 1}, {"+Inf", 1},
}

const (
	target   = `job="checkout-api",instance="checkout-api:8080"`
	checkout = target + `,route="/api/checkout",method="GET"`
	avgSecs  = 0.05 // latência média do trabalho simulado
)

// writeHistory escreve uma série por vez, em ordem de timestamp, como o
// OpenMetrics exige. Só há respostas 200: o histórico é saudável.
func writeHistory(w io.Writer, c historyConfig) {
	steps := int(time.Duration(c.Minutes) * time.Minute / scrapeStep)
	perStep := float64(c.RPS) * scrapeStep.Seconds()
	startMs := c.EndMs - int64(steps)*scrapeStep.Milliseconds()

	series := func(name, labels string, value func(i int) float64) {
		for i := 0; i <= steps; i++ {
			ts := float64(startMs+int64(i)*scrapeStep.Milliseconds()) / 1000
			fmt.Fprintf(w, "%s{%s} %g %.3f\n", name, labels, value(i), ts)
		}
	}
	reqs := func(i int) float64 { return perStep * float64(i) }

	series("http_requests_total", checkout+`,code="200"`, reqs)
	for _, b := range bucketShare {
		share := b.share
		series("http_request_duration_seconds_bucket", checkout+`,le="`+b.le+`"`,
			func(i int) float64 { return float64(int(reqs(i) * share)) })
	}
	series("http_request_duration_seconds_sum", checkout, func(i int) float64 { return reqs(i) * avgSecs })
	series("http_request_duration_seconds_count", checkout, reqs)
	series("up", target, func(int) float64 { return 1 })
	fmt.Fprintln(w, "# EOF")
}
