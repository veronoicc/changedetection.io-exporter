// SPDX-FileCopyrightText: 2024 Stefan Schärmeli <schaermu@pm.me>
// SPDX-License-Identifier: MIT
package collectors

import (
	"encoding/json"
	"testing"

	"github.com/prometheus/client_golang/prometheus/testutil"
	itestutil "github.com/schaermu/changedetection.io-exporter/internal/testutil"
	"github.com/schaermu/changedetection.io-exporter/pkg/cdio"
	"github.com/schaermu/changedetection.io-exporter/pkg/data"
)

var (
	newSystemMetrics = []string{
		"changedetectionio_system_all_muted",
		"changedetectionio_system_all_paused",
		"changedetectionio_system_checking_now",
		"changedetectionio_system_fetch_workers",
		"changedetectionio_system_new_version_available",
		"changedetectionio_system_tag_count",
	}
	expectedSystemMetrics = append([]string{
		"changedetectionio_system_overdue_watch_count",
		"changedetectionio_system_queue_size",
		"changedetectionio_system_uptime",
		"changedetectionio_system_watch_count",
		"changedetectionio_up",
	}, newSystemMetrics...)
)

func baseSystemInfo(watchDb map[string]*data.WatchItem, lastId string) *data.SystemInfo {
	return &data.SystemInfo{
		QueueSize:      0,
		WatchCount:     len(watchDb),
		OverdueWatches: []string{lastId},
		Uptime:         1111.1,
		Version:        "0.1.1",
	}
}

func TestSystemCollector(t *testing.T) {
	lastId, watchDb := itestutil.NewCollectorTestDb()
	info := baseSystemInfo(watchDb, lastId)
	info.CheckingNow = []json.RawMessage{json.RawMessage(`{}`), json.RawMessage(`{}`)}
	info.FetchWorkers = new(int)
	*info.FetchWorkers = 10
	info.TagCount = new(int)
	*info.TagCount = 3
	info.AllPaused = new(bool)
	info.AllMuted = new(bool)
	*info.AllMuted = true
	info.NewVersionAvailable = new(bool)
	*info.NewVersionAvailable = true
	server := itestutil.CreateTestApiServer(t, watchDb, itestutil.WithSystemInfo(info))
	defer server.Close()

	c := NewSystemCollector(cdio.NewTestApiClient(server.URL()))

	itestutil.ExpectMetricCount(t, c, 1, expectedSystemMetrics...)
	itestutil.ExpectMetrics(t, c, "system_metrics.prom", expectedSystemMetrics...)
}

func TestSystemCollector_OlderInstance(t *testing.T) {
	lastId, watchDb := itestutil.NewCollectorTestDb()
	server := itestutil.CreateTestApiServer(t, watchDb, itestutil.WithSystemInfo(baseSystemInfo(watchDb, lastId)))
	defer server.Close()

	c := NewSystemCollector(cdio.NewTestApiClient(server.URL()))

	if n := testutil.CollectAndCount(c, newSystemMetrics...); n != 0 {
		t.Fatalf("expected no new system metrics, got %d", n)
	}
	itestutil.ExpectMetrics(t, c, "system_metrics_legacy.prom", expectedSystemMetrics...)
}

func TestSystemCollector_ApiDown(t *testing.T) {
	_, watchDb := itestutil.NewCollectorTestDb()
	server := itestutil.CreateTestApiServer(t, watchDb)
	server.Close()

	c := NewSystemCollector(cdio.NewTestApiClient(server.URL()))

	itestutil.ExpectMetrics(t, c, "system_metrics_down.prom", expectedSystemMetrics...)
}
