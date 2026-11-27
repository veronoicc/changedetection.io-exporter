// SPDX-FileCopyrightText: 2024 Stefan Schärmeli <schaermu@pm.me>
// SPDX-License-Identifier: MIT
package collectors

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/schaermu/changedetection.io-exporter/pkg/cdio"
	"log/slog"
)

type priceCollector struct {
	baseCollector

	price *prometheus.Desc
}

func NewPriceCollector(client *cdio.ApiClient) *priceCollector {
	return &priceCollector{
		baseCollector: *newBaseCollector(client),
		price: prometheus.NewDesc(
			prometheus.BuildFQName(namespace, "watch", "price"),
			"Current price of an offer type watch",
			priceLabels, nil,
		),
	}
}

func (c *priceCollector) Describe(ch chan<- *prometheus.Desc) {
	ch <- c.price
}

func (c *priceCollector) Collect(ch chan<- prometheus.Metric) {
	c.RLock()
	defer c.RUnlock()

	// check for new watches before collecting metrics
	watches, err := c.ApiClient.GetWatches()
	if err != nil {
		slog.Error("error while fetching watches", "err", err)
	}

	for uuid, watch := range watches {
		// get latest price snapshot
		if pData, err := c.ApiClient.GetLatestPriceSnapshot(uuid); err == nil {
			if metricLabels, err := watch.GetMetrics(uuid); err != nil {
				slog.Error("skipping watch", "uuid", uuid, "err", err)
				continue
			} else {
				ch <- prometheus.MustNewConstMetric(c.price, prometheus.GaugeValue, *pData.Price, append(metricLabels, pData.Currency)...)
			}
		} else {
			slog.Debug("skipping watch without price snapshot", "uuid", uuid, "err", err)
		}
	}
}
