// SPDX-FileCopyrightText: 2024 Stefan Schärmeli <schaermu@pm.me>
// SPDX-License-Identifier: MIT
package collectors

import (
	"errors"
	"log/slog"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/schaermu/changedetection.io-exporter/pkg/cdio"
	"github.com/schaermu/changedetection.io-exporter/pkg/data"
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
	paused                 *prometheus.Desc
	notificationMuted      *prometheus.Desc
	lastError              *prometheus.Desc
	filterFailures         *prometheus.Desc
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
		paused: prometheus.NewDesc(
			prometheus.BuildFQName(namespace, "watch", "paused"),
			"Whether a watch is paused (1) or not (0)",
			labels, nil,
		),
		notificationMuted: prometheus.NewDesc(
			prometheus.BuildFQName(namespace, "watch", "notification_muted"),
			"Whether notifications of a watch are muted (1) or not (0)",
			labels, nil,
		),
		lastError: prometheus.NewDesc(
			prometheus.BuildFQName(namespace, "watch", "last_error"),
			"Whether the last check of a watch failed (1) or not (0)",
			labels, nil,
		),
		filterFailures: prometheus.NewDesc(
			prometheus.BuildFQName(namespace, "watch", "consecutive_filter_failures"),
			"Number of consecutive checks in which the watch's filter was not found",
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
	ch <- c.paused
	ch <- c.notificationMuted
	ch <- c.lastError
	ch <- c.filterFailures
}

func (c *watchCollector) Collect(ch chan<- prometheus.Metric) {
	c.RLock()
	defer c.RUnlock()

	// check for new watches before collecting metrics
	watches, err := c.ApiClient.GetWatches()
	if err != nil {
		slog.Error("error while fetching watches", "err", err)
		return
	}

	forEachWatch(watches, func(uuid string, _ *data.WatchItem) {
		// get latest watch data
		watchData, err := c.ApiClient.GetWatchData(uuid)
		if err != nil {
			if errors.Is(err, cdio.ErrNotFound) {
				slog.Debug("watch disappeared before its details could be fetched", "uuid", uuid)
			} else {
				slog.Error("error while fetching watch", "uuid", uuid, "err", err)
			}
			return
		}
		metricLabels, err := watchData.GetMetrics(uuid)
		if err != nil {
			slog.Error("skipping watch", "uuid", uuid, "err", err)
			return
		}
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
		ch <- prometheus.MustNewConstMetric(c.paused, prometheus.GaugeValue, boolToFloat(watchData.Paused), metricLabels...)
		ch <- prometheus.MustNewConstMetric(c.notificationMuted, prometheus.GaugeValue, boolToFloat(watchData.NotificationMuted), metricLabels...)
		ch <- prometheus.MustNewConstMetric(c.lastError, prometheus.GaugeValue, boolToFloat(bool(watchData.LastError)), metricLabels...)
		ch <- prometheus.MustNewConstMetric(c.filterFailures, prometheus.GaugeValue, float64(watchData.ConsecutiveFilterFailures), metricLabels...)
	})
}
