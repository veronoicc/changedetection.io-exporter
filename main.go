// SPDX-FileCopyrightText: 2024 Stefan Schärmeli <schaermu@pm.me>
// SPDX-License-Identifier: MIT
package main

import (
	"fmt"
	"net/http"
	"os"
	"time"

	_ "github.com/joho/godotenv/autoload"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/schaermu/changedetection.io-exporter/pkg/cdio"
	"github.com/schaermu/changedetection.io-exporter/pkg/collectors"

	promcollectors "github.com/prometheus/client_golang/prometheus/collectors"

	"log/slog"
)

var (
	port     = os.Getenv("PORT")
	logLevel = os.Getenv("LOG_LEVEL")
	apiUrl   = os.Getenv("CDIO_API_BASE_URL")
	apiKey   = os.Getenv("CDIO_API_KEY")
	timeout  = os.Getenv("CDIO_API_TIMEOUT")
)

func init() {
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: parseLogLevel(logLevel)})))
}

func parseLogLevel(s string) slog.Level {
	switch s {
	case "debug":
		return slog.LevelDebug
	case "warn":
		return slog.LevelWarn
	case "error", "fatal":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}

// parseTimeout returns the API request timeout; "" means 10s, "0" disables it.
func parseTimeout(s string) (time.Duration, error) {
	if s == "" {
		return 10 * time.Second, nil
	}
	d, err := time.ParseDuration(s)
	if err != nil {
		return 0, err
	}
	if d < 0 {
		return 0, fmt.Errorf("timeout must not be negative: %s", s)
	}
	return d, nil
}

func landingPage(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write([]byte(`<html><head><title>changedetection.io exporter</title></head><body><h1>changedetection.io exporter</h1><p><a href="/metrics">Metrics</a></p></body></html>`))
}

// healthz reports exporter liveness only; it does not call changedetection.io.
func healthz(w http.ResponseWriter, _ *http.Request) {
	_, _ = w.Write([]byte("ok"))
}

func main() {
	if port == "" {
		port = "9123"
	}
	if apiUrl == "" {
		slog.Error("CDIO_API_BASE_URL environment variable must be set")
		os.Exit(1)
	}
	if apiKey == "" {
		slog.Info("CDIO_API_KEY not set, querying the changedetection.io API without authentication")
	}

	apiTimeout, err := parseTimeout(timeout)
	if err != nil {
		slog.Error("invalid CDIO_API_TIMEOUT", "err", err)
		os.Exit(1)
	}
	client := cdio.NewApiClient(apiUrl, apiKey)
	client.Client.Timeout = apiTimeout
	registry := prometheus.NewPedanticRegistry()

	// register default collectors
	registry.MustRegister(
		promcollectors.NewProcessCollector(promcollectors.ProcessCollectorOpts{}),
		promcollectors.NewGoCollector(),
	)

	// register changedetection.io collectors
	registry.MustRegister(
		collectors.NewSystemCollector(client),
		collectors.NewWatchCollector(client),
		collectors.NewPriceCollector(client),
	)

	// register prometheus handler
	http.Handle("GET /metrics", promhttp.HandlerFor(registry, promhttp.HandlerOpts{
		ErrorLog: slog.NewLogLogger(slog.Default().Handler(), slog.LevelError),
	}))
	http.HandleFunc("GET /{$}", landingPage)
	http.HandleFunc("GET /healthz", healthz)
	slog.Info("Beginning to serve", "port", port)
	if err := http.ListenAndServe(fmt.Sprintf(":%s", port), nil); err != nil {
		slog.Error("http server stopped", "err", err)
		os.Exit(1)
	}
}
