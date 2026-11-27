// SPDX-FileCopyrightText: 2024 Stefan Schärmeli <schaermu@pm.me>
// SPDX-License-Identifier: MIT
package collectors

import (
	"sync"

	"github.com/schaermu/changedetection.io-exporter/pkg/cdio"
)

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
