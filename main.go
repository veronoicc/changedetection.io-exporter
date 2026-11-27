// SPDX-FileCopyrightText: 2024 Stefan Schärmeli <schaermu@pm.me>
// SPDX-License-Identifier: MIT
package main

import (
	"fmt"
	"net/http"
	"os"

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

func main() {
	if port == "" {
		port = "9123"
	}
	if apiUrl == "" || apiKey == "" {
		slog.Error("CDIO_API_BASE_URL and CDIO_API_KEY environment variables must be set")
		os.Exit(1)
	}

	client := cdio.NewApiClient(apiUrl, apiKey)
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
	http.Handle("/metrics", promhttp.HandlerFor(registry, promhttp.HandlerOpts{
		ErrorLog: slog.NewLogLogger(slog.Default().Handler(), slog.LevelError),
	}))
	slog.Info("Beginning to serve", "port", port)
	if err := http.ListenAndServe(fmt.Sprintf(":%s", port), nil); err != nil {
		slog.Error("http server stopped", "err", err)
		os.Exit(1)
	}
}
