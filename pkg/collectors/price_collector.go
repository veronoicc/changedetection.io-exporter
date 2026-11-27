// SPDX-FileCopyrightText: 2024 Stefan Schärmeli <schaermu@pm.me>
// SPDX-License-Identifier: MIT
package collectors

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/schaermu/changedetection.io-exporter/pkg/cdio"
	"github.com/schaermu/changedetection.io-exporter/pkg/data"
	"log/slog"
)

type priceCollector struct {
	baseCollector

	price     *prometheus.Desc
	lastPrice *prometheus.Desc
	inStock   *prometheus.Desc
}

func NewPriceCollector(client *cdio.ApiClient) *priceCollector {
	return &priceCollector{
		baseCollector: *newBaseCollector(client),
		price: prometheus.NewDesc(
			prometheus.BuildFQName(namespace, "watch", "price"),
			"Current price of an offer type watch",
			priceLabels, nil,
		),
		lastPrice: prometheus.NewDesc(
			prometheus.BuildFQName(namespace, "watch", "last_price"),
			"Price of a restock_diff watch before its most recent price change",
			priceLabels, nil,
		),
		inStock: prometheus.NewDesc(
			prometheus.BuildFQName(namespace, "watch", "in_stock"),
			"Whether the product of a restock_diff watch is in stock (1) or not (0)",
			labels, nil,
		),
	}
}

func (c *priceCollector) Describe(ch chan<- *prometheus.Desc) {
	ch <- c.price
	ch <- c.lastPrice
	ch <- c.inStock
}

func (c *priceCollector) Collect(ch chan<- prometheus.Metric) {
	c.RLock()
	defer c.RUnlock()

	// check for new watches before collecting metrics
	watches, err := c.ApiClient.GetWatches()
	if err != nil {
		slog.Error("error while fetching watches", "err", err)
		return
	}

	forEachWatch(watches, func(uuid string, watch *data.WatchItem) {
		metricLabels, err := watch.GetMetrics(uuid)
		if err != nil {
			// the watch collector already logs this at error level
			slog.Debug("skipping watch", "uuid", uuid, "err", err)
			return
		}

		if rs := watch.RestockState; rs != nil {
			if rs.Price != nil {
				ch <- prometheus.MustNewConstMetric(c.price, prometheus.GaugeValue, *rs.Price, metricLabels[0], metricLabels[1], metricLabels[2], rs.Currency)
			}
			if rs.LastPrice != nil {
				ch <- prometheus.MustNewConstMetric(c.lastPrice, prometheus.GaugeValue, *rs.LastPrice, metricLabels[0], metricLabels[1], metricLabels[2], rs.Currency)
			}
			if rs.InStock != nil {
				ch <- prometheus.MustNewConstMetric(c.inStock, prometheus.GaugeValue, boolToFloat(*rs.InStock), metricLabels...)
			}
			return
		}

		// other processors never produce Offer snapshots; "" means an older API that does not report processor
		if watch.Processor != "" && watch.Processor != "text_json_diff" {
			return
		}

		pData, err := c.ApiClient.GetLatestPriceSnapshot(uuid)
		if err != nil {
			slog.Debug("skipping watch without price snapshot", "uuid", uuid, "err", err)
			return
		}
		ch <- prometheus.MustNewConstMetric(c.price, prometheus.GaugeValue, *pData.Price, metricLabels[0], metricLabels[1], metricLabels[2], pData.Currency)
	})
}
