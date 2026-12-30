package main

import (
	"flag"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/naoina/toml"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"

	"github.com/haraldkoch/prometheus-dnssec-exporter/internal/exporter"
)

// Set at build time with -ldflags "-X main.version=... -X main.commit=...".
var (
	version = "dev"
	commit  = "unknown"
)

func main() {
	addr := flag.String("listen-address", ":9204", "Prometheus metrics port")
	conf := flag.String("config", "/etc/dnssec-checks", "Configuration file")
	resolvers := flag.String("resolvers", "8.8.8.8:53,1.1.1.1:53", "Resolvers to use (comma separated)")
	timeout := flag.Duration("timeout", 10*time.Second, "Timeout for network operations")

	flag.Parse()

	f, err := os.Open(*conf)
	if err != nil {
		log.Fatalf("couldn't open configuration file: %v", err)
	}

	logger := log.New(os.Stderr, "", log.LstdFlags)

	r := strings.Split(*resolvers, ",")

	e := exporter.NewDNSSECExporter(*timeout, r, logger)

	if err := toml.NewDecoder(f).Decode(e); err != nil {
		log.Fatalf("couldn't parse configuration file: %v", err)
	}

	prometheus.MustRegister(e)

	http.Handle("/metrics", promhttp.Handler())
	http.HandleFunc("/-/healthy", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("Healthy"))
	})

	log.Printf("Starting prometheus-dnssec-exporter %s (commit %s) on %s", version, commit, *addr)
	log.Fatal(http.ListenAndServe(*addr, nil))
}
