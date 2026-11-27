// SPDX-FileCopyrightText: 2024 Stefan Schärmeli <schaermu@pm.me>
// SPDX-License-Identifier: MIT
package collectors

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/schaermu/changedetection.io-exporter/pkg/cdio"
	"log/slog"
)

type watchCollector struct {
	baseCollector

	checkCount             *prometheus.Desc
	fetchTime              *prometheus.Desc
	notificationAlertCount *prometheus.Desc
	lastCheckStatus        *prometheus.Desc
	lastChanged            *prometheus.Desc
	lastChecked            *prometheus.Desc
	historySnapshotCount   *prometheus.Desc
}

func NewWatchCollector(client *cdio.ApiClient) *watchCollector {
	return &watchCollector{
		baseCollector: *newBaseCollector(client),
		checkCount: prometheus.NewDesc(
			prometheus.BuildFQName(namespace, "watch", "check_count"),
			"Number of checks for a watch",
			labels, nil,
		),
		fetchTime: prometheus.NewDesc(
			prometheus.BuildFQName(namespace, "watch", "fetch_time"),
			"Time it took to fetch the watch",
			labels, nil,
		),
		notificationAlertCount: prometheus.NewDesc(
			prometheus.BuildFQName(namespace, "watch", "notification_alert_count"),
			"Number of notification alerts for a watch",
			labels, nil,
		),
		lastCheckStatus: prometheus.NewDesc(
			prometheus.BuildFQName(namespace, "watch", "last_check_status"),
			"Status of the last check for a watch",
			labels, nil,
		),
		lastChanged: prometheus.NewDesc(
			prometheus.BuildFQName(namespace, "watch", "last_changed_timestamp_seconds"),
			"Unix timestamp of the last detected change of a watch (0 if no change yet)",
			labels, nil,
		),
		lastChecked: prometheus.NewDesc(
			prometheus.BuildFQName(namespace, "watch", "last_checked_timestamp_seconds"),
			"Unix timestamp of the last check of a watch (0 if never checked)",
			labels, nil,
		),
		historySnapshotCount: prometheus.NewDesc(
			prometheus.BuildFQName(namespace, "watch", "history_snapshot_count"),
			"Number of history snapshots stored for a watch",
			labels, nil,
		),
	}
}

func (c *watchCollector) Describe(ch chan<- *prometheus.Desc) {
	ch <- c.checkCount
	ch <- c.fetchTime
	ch <- c.notificationAlertCount
	ch <- c.lastCheckStatus
	ch <- c.lastChanged
	ch <- c.lastChecked
	ch <- c.historySnapshotCount
}

func (c *watchCollector) Collect(ch chan<- prometheus.Metric) {
	c.RLock()
	defer c.RUnlock()

	// check for new watches before collecting metrics
	watches, err := c.ApiClient.GetWatches()
	if err != nil {
		slog.Error("error while fetching watches", "err", err)
	}

	for uuid := range watches {
		// get latest watch data
		if watchData, err := c.ApiClient.GetWatchData(uuid); err == nil {
			if metricLabels, err := watchData.GetMetrics(uuid); err != nil {
				slog.Error("skipping watch", "uuid", uuid, "err", err)
				continue
			} else {
				ch <- prometheus.MustNewConstMetric(c.checkCount, prometheus.CounterValue, float64(watchData.CheckCount), metricLabels...)
				ch <- prometheus.MustNewConstMetric(c.fetchTime, prometheus.GaugeValue, watchData.FetchTime, metricLabels...)
				ch <- prometheus.MustNewConstMetric(c.notificationAlertCount, prometheus.CounterValue, float64(watchData.NotificationAlertCount), metricLabels...)
				if watchData.LastCheckStatus != nil {
					ch <- prometheus.MustNewConstMetric(c.lastCheckStatus, prometheus.GaugeValue, float64(*watchData.LastCheckStatus), metricLabels...)
				}
				ch <- prometheus.MustNewConstMetric(c.lastChanged, prometheus.GaugeValue, float64(watchData.LastChanged), metricLabels...)
				ch <- prometheus.MustNewConstMetric(c.lastChecked, prometheus.GaugeValue, float64(watchData.LastChecked), metricLabels...)
				if watchData.HistoryN != nil {
					ch <- prometheus.MustNewConstMetric(c.historySnapshotCount, prometheus.GaugeValue, float64(*watchData.HistoryN), metricLabels...)
				}
			}
		} else {
			slog.Error("error while fetching watch", "uuid", uuid, "err", err)
		}
	}
}
