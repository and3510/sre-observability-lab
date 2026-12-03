// Command alert-sink recebe os webhooks do Alertmanager e imprime cada alerta
// numa linha legível. Faz o papel de "pager" e de "fila de tickets" no
// laboratório: docker compose logs -f alert-sink
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"sort"
	"strings"
)

// payload é o subconjunto do webhook do Alertmanager (versão 4) que usamos.
type payload struct {
	Status string  `json:"status"`
	Alerts []alert `json:"alerts"`
}

type alert struct {
	Status      string            `json:"status"`
	Labels      map[string]string `json:"labels"`
	Annotations map[string]string `json:"annotations"`
	StartsAt    string            `json:"startsAt"`
}

// format transforma o webhook em linhas, uma por alerta.
func format(channel string, p payload) []string {
	var out []string
	for _, a := range p.Alerts {
		keys := make([]string, 0, len(a.Labels))
		for k := range a.Labels {
			if k != "alertname" {
				keys = append(keys, k)
			}
		}
		sort.Strings(keys)
		var lbls []string
		for _, k := range keys {
			lbls = append(lbls, k+"="+a.Labels[k])
		}
		out = append(out, fmt.Sprintf("[%s] %-8s %s {%s} %s | runbook: %s",
			strings.ToUpper(channel), strings.ToUpper(a.Status), a.Labels["alertname"],
			strings.Join(lbls, ", "), a.Annotations["summary"], a.Annotations["runbook_url"]))
	}
	return out
}

func handler(channel string, logger *log.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var p payload
		if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&p); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		for _, line := range format(channel, p) {
			logger.Println(line)
		}
		w.WriteHeader(http.StatusOK)
	}
}

func main() {
	addr := flag.String("listen", ":9099", "endereço HTTP")
	flag.Parse()
	logger := log.New(os.Stdout, "", log.LstdFlags)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /page", handler("page", logger))
	mux.HandleFunc("POST /ticket", handler("ticket", logger))
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) { io.WriteString(w, "ok\n") })
	logger.Printf("alert-sink ouvindo em %s (POST /page e /ticket)", *addr)
	log.Fatal(http.ListenAndServe(*addr, mux))
}
