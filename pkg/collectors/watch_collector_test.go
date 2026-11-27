// SPDX-FileCopyrightText: 2024 Stefan Schärmeli <schaermu@pm.me>
// SPDX-License-Identifier: MIT
package collectors

import (
	"strings"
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
		"changedetectionio_watch_last_changed_timestamp_seconds",
		"changedetectionio_watch_last_checked_timestamp_seconds",
		"changedetectionio_watch_history_snapshot_count",
		"changedetectionio_watch_paused",
		"changedetectionio_watch_notification_muted",
		"changedetectionio_watch_last_error",
		"changedetectionio_watch_consecutive_filter_failures",
	}
)

func TestWatchCollector(t *testing.T) {
	_, watchDb := testutil.NewCollectorTestDb()
	server := testutil.CreateTestApiServer(t, watchDb)
	defer server.Close()

	client := cdio.NewTestApiClient(server.URL())
	c := NewWatchCollector(client)

	testutil.ExpectMetricCount(t, c, 2, expectedWatchMetrics...)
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

func TestWatchCollector_ManyWatches(t *testing.T) {
	server := testutil.CreateTestApiServer(t, testutil.NewWatchDb(50))
	defer server.Close()

	c := NewWatchCollector(cdio.NewTestApiClient(server.URL()))

	testutil.ExpectMetricCount(t, c, 50, "changedetectionio_watch_check_count")
}

func TestWatchCollector_OmitsLastCheckStatusWhenMissing(t *testing.T) {
	_, watchDb := testutil.NewCollectorTestDb()
	for _, w := range watchDb {
		w.LastCheckStatus = nil
	}
	server := testutil.CreateTestApiServer(t, watchDb)
	defer server.Close()

	c := NewWatchCollector(cdio.NewTestApiClient(server.URL()))

	if n := promtestutil.CollectAndCount(c, "changedetectionio_watch_last_check_status"); n != 0 {
		t.Fatalf("Expected 0 last_check_status series, got %d", n)
	}
}

func TestWatchCollector_UntitledWatchUsesPageTitle(t *testing.T) {
	_, watchDb := testutil.NewCollectorTestDb()
	emptyUuid, untitled := testutil.NewTestItem("", 100, "CHF", 20, 15, 10)
	untitled.Url = "https://www.untitled.org/"
	untitled.PageTitle = "Untitled Page"
	watchDb[emptyUuid] = untitled
	server := testutil.CreateTestApiServer(t, watchDb)
	defer server.Close()

	c := NewWatchCollector(cdio.NewTestApiClient(server.URL()))

	expected := `# HELP changedetectionio_watch_check_count Number of checks for a watch
# TYPE changedetectionio_watch_check_count counter
changedetectionio_watch_check_count{source="www.item-1.org",title="Item 1",uuid="8df67c7f-824d-5f6b-a1bc-2af92f4886ab"} 20
changedetectionio_watch_check_count{source="www.item-2.org",title="Item 2",uuid="6d5c17f9-5797-5836-b164-de8b7ce0ccda"} 20
changedetectionio_watch_check_count{source="www.untitled.org",title="Untitled Page",uuid="0a68eb57-c88a-5f34-9e9d-27f85e68af4f"} 20
`
	if err := promtestutil.CollectAndCompare(c, strings.NewReader(expected), "changedetectionio_watch_check_count"); err != nil {
		t.Fatal(err)
	}
}
