// SPDX-FileCopyrightText: 2024 Stefan Schärmeli <schaermu@pm.me>
// SPDX-License-Identifier: MIT
package collectors

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	promtestutil "github.com/prometheus/client_golang/prometheus/testutil"
	"github.com/schaermu/changedetection.io-exporter/internal/testutil"
	"github.com/schaermu/changedetection.io-exporter/pkg/cdio"
	"github.com/schaermu/changedetection.io-exporter/pkg/data"
)

var (
	expectedPriceMetrics   = []string{"changedetectionio_watch_price"}
	expectedRestockMetrics = []string{"changedetectionio_watch_price", "changedetectionio_watch_last_price", "changedetectionio_watch_in_stock"}
)

func TestPriceCollector(t *testing.T) {
	_, watchDb := testutil.NewCollectorTestDb()
	server := testutil.CreateTestApiServer(t, watchDb)
	defer server.Close()

	client := cdio.NewTestApiClient(server.URL())
	c := NewPriceCollector(client)

	testutil.ExpectMetricCount(t, c, 2, expectedPriceMetrics...)
	testutil.ExpectMetrics(t, c, "price_metrics.prom", expectedPriceMetrics...)
}

func TestPriceCollector_RemoveWatchDuringRuntime(t *testing.T) {
	keyToRemove, watchDb := testutil.NewCollectorTestDb()
	server := testutil.CreateTestApiServer(t, watchDb)
	defer server.Close()

	client := cdio.NewTestApiClient(server.URL())
	c := NewPriceCollector(client)

	testutil.ExpectMetricCount(t, c, 2, expectedPriceMetrics...)

	delete(watchDb, keyToRemove)

	testutil.ExpectMetricCount(t, c, 1, expectedPriceMetrics...)
	testutil.ExpectMetrics(t, c, "price_metrics_autounregister.prom", expectedPriceMetrics...)
}

func TestPriceCollector_NewWatchDuringRuntime(t *testing.T) {
	_, watchDb := testutil.NewCollectorTestDb()
	server := testutil.CreateTestApiServer(t, watchDb)
	defer server.Close()

	client := cdio.NewTestApiClient(server.URL())
	c := NewPriceCollector(client)

	testutil.ExpectMetricCount(t, c, 2, expectedPriceMetrics...)

	// now add a new watch and expect the collector to pick it up
	uuid, newItem := testutil.NewTestItem("Item 3", 300, "USD", 0, 0, 0)
	watchDb[uuid] = newItem

	testutil.ExpectMetricCount(t, c, 3, expectedPriceMetrics...)
	testutil.ExpectMetrics(t, c, "price_metrics_autoregister.prom", expectedPriceMetrics...)
}

func TestPriceCollector_UntitledWatchUsesPageTitle(t *testing.T) {
	_, watchDb := testutil.NewCollectorTestDb()
	emptyUuid, untitled := testutil.NewTestItem("", 100, "CHF", 20, 15, 10)
	untitled.Url = "https://www.untitled.org/"
	untitled.PageTitle = "Untitled Page"
	watchDb[emptyUuid] = untitled
	server := testutil.CreateTestApiServer(t, watchDb)
	defer server.Close()

	c := NewPriceCollector(cdio.NewTestApiClient(server.URL()))

	expected := `# HELP changedetectionio_watch_price Current price of an offer type watch
# TYPE changedetectionio_watch_price gauge
changedetectionio_watch_price{currency="USD",source="www.item-1.org",title="Item 1",uuid="8df67c7f-824d-5f6b-a1bc-2af92f4886ab"} 100
changedetectionio_watch_price{currency="USD",source="www.item-2.org",title="Item 2",uuid="6d5c17f9-5797-5836-b164-de8b7ce0ccda"} 200
changedetectionio_watch_price{currency="CHF",source="www.untitled.org",title="Untitled Page",uuid="0a68eb57-c88a-5f34-9e9d-27f85e68af4f"} 100
`
	if err := promtestutil.CollectAndCompare(c, strings.NewReader(expected), expectedPriceMetrics...); err != nil {
		t.Fatal(err)
	}
}

func TestPriceCollector_RestockWatch(t *testing.T) {
	watchDb := map[string]*data.WatchItem{}
	id1, item1 := testutil.NewTestItem("Item 1", 100, "USD", 20, 15, 10)
	watchDb[id1] = item1
	id2, restock := testutil.NewRestockTestItem("Restock 1", 49.9, 59.9, "EUR", true)
	watchDb[id2] = restock
	server := testutil.CreateTestApiServer(t, watchDb)
	defer server.Close()

	c := NewPriceCollector(cdio.NewTestApiClient(server.URL()))

	if n := promtestutil.CollectAndCount(c, expectedRestockMetrics...); n != 4 {
		t.Fatalf("expected 4 series, got %d", n)
	}
	testutil.ExpectMetrics(t, c, "price_metrics_restock.prom", expectedRestockMetrics...)
}

func TestPriceCollector_ManyWatches(t *testing.T) {
	server := testutil.CreateTestApiServer(t, testutil.NewWatchDb(50))
	defer server.Close()

	c := NewPriceCollector(cdio.NewTestApiClient(server.URL()))

	testutil.ExpectMetricCount(t, c, 50, expectedPriceMetrics...)
}

func TestPriceCollector_RestockWatchWithoutState(t *testing.T) {
	_, watchDb := testutil.NewCollectorTestDb()
	id, item := testutil.NewRestockTestItem("Restock 1", 0, 0, "EUR", true)
	item.RestockState = &data.RestockState{}
	watchDb[id] = item
	server := testutil.CreateTestApiServer(t, watchDb)
	defer server.Close()

	c := NewPriceCollector(cdio.NewTestApiClient(server.URL()))

	if n := promtestutil.CollectAndCount(c, expectedRestockMetrics...); n != 2 {
		t.Fatalf("expected 2 series (Item 1 and Item 2 prices), got %d", n)
	}
}

func TestPriceCollector_RestockWatchWithStringPrice(t *testing.T) {
	id, restock := testutil.NewRestockTestItem("Restock 1", 0, 0, "EUR", true)
	body, err := json.Marshal(map[string]*data.WatchItem{id: restock})
	if err != nil {
		t.Fatal(err)
	}
	// upstream may serve the price as a string
	body = bytes.Replace(body, []byte(`"price":0`), []byte(`"price":"19.99"`), 1)
	server := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, _ *http.Request) {
		rw.Header().Set("Content-Type", "application/json")
		_, _ = rw.Write(body)
	}))
	defer server.Close()

	c := NewPriceCollector(cdio.NewTestApiClient(server.URL))

	expected := `# HELP changedetectionio_watch_price Current price of an offer type watch
# TYPE changedetectionio_watch_price gauge
changedetectionio_watch_price{currency="EUR",source="www.restock-1.org",title="Restock 1",uuid="435fb9f1-47f5-5c64-b6a7-c6836c3755f6"} 19.99
`
	if err := promtestutil.CollectAndCompare(c, strings.NewReader(expected), "changedetectionio_watch_price"); err != nil {
		t.Fatal(err)
	}
}

func TestPriceCollector_SkipsTextSnapshots(t *testing.T) {
	_, watchDb := testutil.NewCollectorTestDb()
	id, item := testutil.NewTestItem("Text 1", 0, "", 20, 15, 10)
	item.PriceData = nil
	watchDb[id] = item
	server := testutil.CreateTestApiServer(t, watchDb, testutil.WithRawSnapshot(id, "Just text"))
	defer server.Close()

	c := NewPriceCollector(cdio.NewTestApiClient(server.URL()))

	testutil.ExpectMetricCount(t, c, 2, expectedPriceMetrics...)
}

func TestPriceCollector_SkipsOtherProcessors(t *testing.T) {
	_, watchDb := testutil.NewCollectorTestDb()
	for _, w := range watchDb {
		if w.Title == "Item 2" {
			w.Processor = "image_ssim_diff"
		}
	}
	server := testutil.CreateTestApiServer(t, watchDb)
	defer server.Close()

	c := NewPriceCollector(cdio.NewTestApiClient(server.URL()))

	testutil.ExpectMetricCount(t, c, 1, expectedPriceMetrics...)
	testutil.ExpectMetrics(t, c, "price_metrics_autounregister.prom", expectedPriceMetrics...)
}
