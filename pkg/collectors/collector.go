// SPDX-FileCopyrightText: 2024 Stefan Schärmeli <schaermu@pm.me>
// SPDX-License-Identifier: MIT
package collectors

import (
	"sync"

	"github.com/schaermu/changedetection.io-exporter/pkg/cdio"
	"github.com/schaermu/changedetection.io-exporter/pkg/data"
)

// fetchConcurrency caps the number of simultaneous per-watch API requests.
const fetchConcurrency = 8

var (
	namespace = "changedetectionio"
	labels    = []string{"uuid", "title", "source"}
	// priceLabels is labels plus currency, kept as a literal to avoid append aliasing.
	priceLabels = []string{"uuid", "title", "source", "currency"}
)

type baseCollector struct {
	sync.RWMutex

	ApiClient *cdio.ApiClient
}

func newBaseCollector(client *cdio.ApiClient) *baseCollector {
	return &baseCollector{
		ApiClient: client,
	}
}

func boolToFloat(b bool) float64 {
	if b {
		return 1
	}
	return 0
}

// forEachWatch calls fn for every watch with at most fetchConcurrency calls in flight and blocks until all return.
func forEachWatch(watches map[string]*data.WatchItem, fn func(uuid string, watch *data.WatchItem)) {
	var wg sync.WaitGroup
	sem := make(chan struct{}, fetchConcurrency)
	for uuid, watch := range watches {
		sem <- struct{}{}
		wg.Go(func() {
			defer func() { <-sem }()
			fn(uuid, watch)
		})
	}
	wg.Wait()
}
