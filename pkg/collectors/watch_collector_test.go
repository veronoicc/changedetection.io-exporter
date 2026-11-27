// SPDX-FileCopyrightText: 2024 Stefan Schärmeli <schaermu@pm.me>
// SPDX-License-Identifier: MIT
package collectors

import (
	"testing"

	promtestutil "github.com/prometheus/client_golang/prometheus/testutil"

	"github.com/schaermu/changedetection.io-exporter/internal/testutil"
	"github.com/schaermu/changedetection.io-exporter/pkg/cdio"
)

var (
	expectedWatchMetrics = []string{
		"changedetectionio_watch_check_count",
		"changedetectionio_watch_fetch_time",
		"changedetectionio_watch_notification_alert_count",
		"changedetectionio_watch_last_check_status",
	}
)

func TestWatchCollector(t *testing.T) {
	_, watchDb := testutil.NewCollectorTestDb()
	server := testutil.CreateTestApiServer(t, watchDb)
	defer server.Close()

	client := cdio.NewTestApiClient(server.URL())
	c := NewWatchCollector(client)

	//testutil.ExpectMetricCount(t, c, 2, expectedWatchMetrics...)
	testutil.ExpectMetrics(t, c, "watch_metrics.prom", expectedWatchMetrics...)
}

func TestWatchCollector_DuplicateTitleAndHost(t *testing.T) {
	_, watchDb := testutil.NewCollectorTestDb()
	_, dup := testutil.NewTestItem("Item 1", 100, "USD", 20, 15, 10)
	watchDb["11111111-1111-1111-1111-111111111111"] = dup
	server := testutil.CreateTestApiServer(t, watchDb)
	defer server.Close()

	c := NewWatchCollector(cdio.NewTestApiClient(server.URL()))

	if n := promtestutil.CollectAndCount(c, "changedetectionio_watch_check_count"); n != 3 {
		t.Fatalf("Expected 3 check_count series, got %d", n)
	}
}

func TestWatchCollector_IgnoresWatchesWithoutTitle(t *testing.T) {
	_, watchDb := testutil.NewCollectorTestDb()
	server := testutil.CreateTestApiServer(t, watchDb)
	emptyUuid, emptyTitleItem := testutil.NewTestItem("", 100, "CHF", 20, 15, 10)
	watchDb[emptyUuid] = emptyTitleItem
	defer server.Close()

	client := cdio.NewTestApiClient(server.URL())
	c := NewWatchCollector(client)

	testutil.ExpectMetrics(t, c, "watch_metrics.prom", expectedWatchMetrics...)
}
