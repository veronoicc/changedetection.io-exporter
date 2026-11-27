// SPDX-FileCopyrightText: 2024 Stefan Schärmeli <schaermu@pm.me>
// SPDX-License-Identifier: MIT
package cdio

import (
	"bytes"
	"errors"
	"log/slog"
	"strings"
	"testing"

	"github.com/schaermu/changedetection.io-exporter/internal/testutil"
	"github.com/schaermu/changedetection.io-exporter/pkg/data"
)

func TestGetRequestApiKey(t *testing.T) {
	watchDb := testutil.NewWatchDb(2)
	server := testutil.CreateTestApiServer(t, watchDb)
	defer server.Close()

	apiKey := "manual-api-key"

	api := NewApiClient(server.URL(), apiKey)
	request, err := api.getRequest("GET", "/watch", nil)
	testutil.Ok(t, err)
	testutil.Equals(t, apiKey, request.Header.Get("x-api-key"))
}

func TestGetRequest_NoApiKey(t *testing.T) {
	api := NewApiClient("http://localhost", "")
	request, err := api.getRequest("GET", "/watch", nil)
	testutil.Ok(t, err)
	testutil.Equals(t, 0, len(request.Header.Values("x-api-key")))
}

func TestGetRequest_DoesNotLogApiKey(t *testing.T) {
	var buf bytes.Buffer
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug})))
	t.Cleanup(func() { slog.SetDefault(prev) })

	server := testutil.CreateTestApiServer(t, testutil.NewWatchDb(1))
	defer server.Close()

	_, err := NewApiClient(server.URL(), "super-secret-key").GetWatches()
	testutil.Ok(t, err)
	testutil.Assert(t, strings.Contains(buf.String(), "/api/v1/watch"), "expected request url in log, got %q", buf.String())
	testutil.Assert(t, !strings.Contains(buf.String(), "super-secret-key"), "api key leaked into log: %q", buf.String())
}

func TestGetWatches(t *testing.T) {
	watchDb := testutil.NewWatchDb(1)
	uuid, watch := testutil.NewTestItem("Test Me", 100, "USD", 20, 15, 10)
	watchDb[uuid] = watch
	server := testutil.CreateTestApiServer(t, watchDb)
	defer server.Close()

	api := NewTestApiClient(server.URL())
	watches, err := api.GetWatches()
	testutil.Ok(t, err)
	testutil.Equals(t, 2, len(watches))
	testutil.Equals(t, "Test Me", watches[uuid].Title)
}

func TestGetWatchData(t *testing.T) {
	watchDb := testutil.NewWatchDb(1)
	uuid, watch := testutil.NewTestItem("Test Me", 100, "USD", 20, 15, 10)
	watch.CheckCount = 2
	watchDb[uuid] = watch
	server := testutil.CreateTestApiServer(t, watchDb)
	defer server.Close()

	api := NewTestApiClient(server.URL())
	watchItem, err := api.GetWatchData(uuid)

	testutil.Ok(t, err)
	testutil.Equals(t, "Test Me", watchItem.Title)
	testutil.Equals(t, 2, watchItem.CheckCount)
}

func TestGetWatchData_NotFound(t *testing.T) {
	watchDb := testutil.NewWatchDb(2)
	server := testutil.CreateTestApiServer(t, watchDb)
	defer server.Close()

	nonExistingId := "i-surely-do-not-exist"

	api := NewTestApiClient(server.URL())
	watchItem, err := api.GetWatchData(nonExistingId)

	testutil.Assert(t, errors.Is(err, ErrNotFound), "expected ErrNotFound, got %v", err)
	testutil.Equals(t, (*data.WatchItem)(nil), watchItem)
}

func TestSetBaseUrl(t *testing.T) {
	api := NewApiClient("http://localhost:8080", "foo-bar-key")
	api.SetBaseUrl("http://localhost:8081")
	testutil.Equals(t, "http://localhost:8081/api/v1", api.baseUrl)
}

func TestGetLatestPriceSnapshot(t *testing.T) {
	watchDb := testutil.NewWatchDb(1)
	uuid, watchItem := testutil.NewTestItem("Test Me", 100, "USD", 20, 15, 10)
	watchDb[uuid] = watchItem
	server := testutil.CreateTestApiServer(t, watchDb)
	defer server.Close()

	api := NewTestApiClient(server.URL())
	priceData, err := api.GetLatestPriceSnapshot(uuid)

	testutil.Ok(t, err)
	testutil.Equals(t, float64(100), *priceData.Price)
	testutil.Equals(t, "USD", priceData.Currency)
}

func TestGetLastestPriceSnapshot_NotFound(t *testing.T) {
	watchDb := testutil.NewWatchDb(2)
	server := testutil.CreateTestApiServer(t, watchDb)
	defer server.Close()

	nonExistingId := "i-surely-do-not-exist"

	api := NewTestApiClient(server.URL())
	priceData, err := api.GetLatestPriceSnapshot(nonExistingId)
	testutil.Assert(t, errors.Is(err, ErrNotFound), "expected ErrNotFound, got %v", err)
	testutil.Equals(t, (*data.PriceData)(nil), priceData)
}

func TestGetLatestPriceSnapshot_ArrayPriceData(t *testing.T) {
	watchDb := testutil.NewWatchDb(0)
	uuid, watchItem := testutil.NewTestItem("Test Me", 100, "USD", 20, 15, 10)
	watchDb[uuid] = watchItem
	server := testutil.CreateTestApiServer(t, watchDb, testutil.WithPricesAsArray())
	defer server.Close()

	api := NewTestApiClient(server.URL())
	priceData, err := api.GetLatestPriceSnapshot(uuid)

	testutil.Ok(t, err)
	testutil.Equals(t, float64(100), *priceData.Price)
	testutil.Equals(t, "USD", priceData.Currency)
}

func rawSnapshotErr(t *testing.T, body string) (*data.PriceData, error) {
	watchDb := testutil.NewWatchDb(0)
	uuid, watchItem := testutil.NewTestItem("Test Me", 100, "USD", 20, 15, 10)
	watchDb[uuid] = watchItem
	server := testutil.CreateTestApiServer(t, watchDb, testutil.WithRawSnapshot(uuid, body))
	defer server.Close()

	return NewTestApiClient(server.URL()).GetLatestPriceSnapshot(uuid)
}

func TestGetLatestPriceSnapshot_TextSnapshot(t *testing.T) {
	priceData, err := rawSnapshotErr(t, "Just some page text")
	testutil.Assert(t, err != nil, "expected error for text snapshot")
	testutil.Equals(t, (*data.PriceData)(nil), priceData)
}

func TestGetLatestPriceSnapshot_EmptyArray(t *testing.T) {
	priceData, err := rawSnapshotErr(t, "[]")
	testutil.Assert(t, errors.Is(err, ErrNoPriceData), "expected ErrNoPriceData, got %v", err)
	testutil.Equals(t, (*data.PriceData)(nil), priceData)
}

func TestGetLatestPriceSnapshot_NoPriceField(t *testing.T) {
	priceData, err := rawSnapshotErr(t, `{"@type":"Product","name":"x"}`)
	testutil.Assert(t, errors.Is(err, ErrNoPriceData), "expected ErrNoPriceData, got %v", err)
	testutil.Equals(t, (*data.PriceData)(nil), priceData)
}

func TestGetWatches_Forbidden(t *testing.T) {
	server := testutil.CreateTestApiServer(t, testutil.NewWatchDb(1), testutil.WithForcedStatus(403))
	defer server.Close()

	watches, err := NewTestApiClient(server.URL()).GetWatches()
	testutil.Assert(t, err != nil && strings.Contains(err.Error(), "403"), "expected 403 error, got %v", err)
	testutil.Equals(t, 0, len(watches))
}

func TestGetSystemInfo_Forbidden(t *testing.T) {
	server := testutil.CreateTestApiServer(t, testutil.NewWatchDb(1), testutil.WithForcedStatus(403))
	defer server.Close()

	info, err := NewTestApiClient(server.URL()).GetSystemInfo()
	testutil.Assert(t, err != nil && strings.Contains(err.Error(), "403"), "expected 403 error, got %v", err)
	testutil.Equals(t, (*data.SystemInfo)(nil), info)
}

func TestGetSystemInfo(t *testing.T) {
	watchDb := testutil.NewWatchDb(1)
	server := testutil.CreateTestApiServer(t, watchDb, testutil.WithSystemInfo(&data.SystemInfo{
		Version: "1.0.0",
	}))
	defer server.Close()

	api := NewTestApiClient(server.URL())
	info, err := api.GetSystemInfo()

	testutil.Ok(t, err)
	testutil.Equals(t, "1.0.0", info.Version)
}
