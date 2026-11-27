// SPDX-FileCopyrightText: 2024 Stefan Schärmeli <schaermu@pm.me>
// SPDX-License-Identifier: MIT
package collectors

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/schaermu/changedetection.io-exporter/pkg/cdio"
	"log/slog"
)

type systemCollector struct {
	baseCollector

	queueSize    *prometheus.Desc
	overdueCount *prometheus.Desc
	uptime       *prometheus.Desc
	watchCount   *prometheus.Desc

	checkingNow         *prometheus.Desc
	fetchWorkers        *prometheus.Desc
	tagCount            *prometheus.Desc
	allPaused           *prometheus.Desc
	allMuted            *prometheus.Desc
	newVersionAvailable *prometheus.Desc
	up                  *prometheus.Desc
}

func systemDesc(name, help string) *prometheus.Desc {
	return prometheus.NewDesc(prometheus.BuildFQName(namespace, "system", name), help, []string{"version"}, nil)
}

func NewSystemCollector(client *cdio.ApiClient) *systemCollector {
	return &systemCollector{
		baseCollector: *newBaseCollector(client),
		queueSize: prometheus.NewDesc(
			prometheus.BuildFQName(namespace, "system", "queue_size"),
			"Current changedetection.io instance queue size",
			[]string{"version"}, nil,
		),
		watchCount: prometheus.NewDesc(
			prometheus.BuildFQName(namespace, "system", "watch_count"),
			"Current changedetection.io instance watch count",
			[]string{"version"}, nil,
		),
		overdueCount: prometheus.NewDesc(
			prometheus.BuildFQName(namespace, "system", "overdue_watch_count"),
			"Current changedetection.io instance overdue watch count",
			[]string{"version"}, nil,
		),
		uptime: prometheus.NewDesc(
			prometheus.BuildFQName(namespace, "system", "uptime"),
			"Current changedetection.io instance system uptime",
			[]string{"version"}, nil,
		),
		checkingNow:         systemDesc("checking_now", "Number of watches currently being checked"),
		fetchWorkers:        systemDesc("fetch_workers", "Number of configured fetch workers"),
		tagCount:            systemDesc("tag_count", "Number of tags (groups)"),
		allPaused:           systemDesc("all_paused", "Whether all watches are paused globally (1) or not (0)"),
		allMuted:            systemDesc("all_muted", "Whether notifications are muted globally (1) or not (0)"),
		newVersionAvailable: systemDesc("new_version_available", "Whether a newer changedetection.io version is available (1) or not (0)"),
		up: prometheus.NewDesc(
			prometheus.BuildFQName(namespace, "", "up"),
			"Whether the last query of the changedetection.io API was successful (1) or not (0)",
			nil, nil,
		),
	}
}

func (c *systemCollector) Describe(ch chan<- *prometheus.Desc) {
	ch <- c.queueSize
	ch <- c.watchCount
	ch <- c.overdueCount
	ch <- c.uptime
	ch <- c.checkingNow
	ch <- c.fetchWorkers
	ch <- c.tagCount
	ch <- c.allPaused
	ch <- c.allMuted
	ch <- c.newVersionAvailable
	ch <- c.up
}

func (c *systemCollector) Collect(ch chan<- prometheus.Metric) {
	c.RLock()
	defer c.RUnlock()

	system, err := c.ApiClient.GetSystemInfo()
	if err != nil {
		slog.Error("error while fetching system info", "err", err)
		ch <- prometheus.MustNewConstMetric(c.up, prometheus.GaugeValue, 0)
		return
	}
	ch <- prometheus.MustNewConstMetric(c.up, prometheus.GaugeValue, 1)
	gauge := func(d *prometheus.Desc, v float64) {
		ch <- prometheus.MustNewConstMetric(d, prometheus.GaugeValue, v, system.Version)
	}
	gauge(c.queueSize, float64(system.QueueSize))
	gauge(c.watchCount, float64(system.WatchCount))
	gauge(c.overdueCount, float64(len(system.OverdueWatches)))
	gauge(c.uptime, float64(system.Uptime))

	// fields introduced in newer changedetection.io versions are skipped when absent
	if system.CheckingNow != nil {
		gauge(c.checkingNow, float64(len(system.CheckingNow)))
	}
	if system.FetchWorkers != nil {
		gauge(c.fetchWorkers, float64(*system.FetchWorkers))
	}
	if system.TagCount != nil {
		gauge(c.tagCount, float64(*system.TagCount))
	}
	if system.AllPaused != nil {
		gauge(c.allPaused, boolToFloat(*system.AllPaused))
	}
	if system.AllMuted != nil {
		gauge(c.allMuted, boolToFloat(*system.AllMuted))
	}
	if system.NewVersionAvailable != nil {
		gauge(c.newVersionAvailable, boolToFloat(*system.NewVersionAvailable))
	}
}
