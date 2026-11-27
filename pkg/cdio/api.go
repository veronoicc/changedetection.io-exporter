// SPDX-FileCopyrightText: 2024 Stefan Schärmeli <schaermu@pm.me>
// SPDX-License-Identifier: MIT
package cdio

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"

	"github.com/schaermu/changedetection.io-exporter/pkg/data"
	"log/slog"
)

var ErrNotFound = errors.New("not found")

type ApiClient struct {
	Client  *http.Client
	baseUrl string
	key     string
}

func NewApiClient(baseUrl string, key string) *ApiClient {
	return &ApiClient{
		Client:  &http.Client{},
		baseUrl: fmt.Sprintf("%s/api/v1", baseUrl),
		key:     key,
	}
}

func NewTestApiClient(url string) *ApiClient {
	return NewApiClient(url, "foo-bar-key")
}

func (client *ApiClient) SetBaseUrl(baseUrl string) {
	client.baseUrl = fmt.Sprintf("%s/api/v1", baseUrl)
}

func (client *ApiClient) getRequest(method string, url string, body io.Reader) (*http.Request, error) {
	targetUrl := fmt.Sprintf("%s/%s", client.baseUrl, url)
	slog.Debug("api request", "method", method, "url", targetUrl)
	req, err := http.NewRequest(method, targetUrl, body)
	if err != nil {
		slog.Error("error while building request", "err", err)
		return nil, err
	}
	req.Header.Add("x-api-key", client.key)
	return req, nil
}

func (client *ApiClient) get(path string) ([]byte, error) {
	req, err := client.getRequest("GET", path, nil)
	if err != nil {
		return nil, err
	}

	res, err := client.Client.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode == http.StatusNotFound {
		return nil, fmt.Errorf("GET %s: %w", path, ErrNotFound)
	}
	if res.StatusCode < 200 || res.StatusCode > 299 {
		return nil, fmt.Errorf("GET %s: unexpected status %s", path, res.Status)
	}
	return io.ReadAll(res.Body)
}

func (client *ApiClient) GetWatches() (map[string]*data.WatchItem, error) {
	body, err := client.get("watch")
	if err != nil {
		return nil, err
	}

	watches := make(map[string]*data.WatchItem)
	if err = json.Unmarshal(body, &watches); err != nil {
		return nil, err
	}
	return watches, nil
}

func (client *ApiClient) GetWatchData(id string) (*data.WatchItem, error) {
	body, err := client.get(fmt.Sprintf("watch/%s", id))
	if err != nil {
		return nil, err
	}

	var watchItem = data.WatchItem{}
	if err = json.Unmarshal(body, &watchItem); err != nil {
		return nil, err
	}
	return &watchItem, nil
}

func (client *ApiClient) GetLatestPriceSnapshot(id string) (*data.PriceData, error) {
	bodyText, err := client.get(fmt.Sprintf("watch/%s/history/latest", id))
	if err != nil {
		return nil, err
	}

	var priceData = data.PriceData{}
	err = json.Unmarshal(bodyText, &priceData)
	if err != nil {
		// check if the error is due to the response being an array
		if err.Error() == "json: cannot unmarshal array into Go value of type data.PriceData" {
			var priceDataArray []data.PriceData
			err = json.Unmarshal(bodyText, &priceDataArray)
			if err != nil {
				slog.Error("error while decoding price snapshot", "err", err)
				return nil, err
			}
			return &priceDataArray[0], nil
		}
		slog.Error("error while decoding price snapshot", "err", err)
		return nil, err
	}
	return &priceData, nil
}

func (client *ApiClient) GetSystemInfo() (*data.SystemInfo, error) {
	body, err := client.get("systeminfo")
	if err != nil {
		return nil, err
	}

	var systemInfo = data.SystemInfo{}
	if err = json.Unmarshal(body, &systemInfo); err != nil {
		return nil, err
	}
	return &systemInfo, nil
}
