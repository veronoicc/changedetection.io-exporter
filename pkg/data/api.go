// SPDX-FileCopyrightText: 2024 Stefan Schärmeli <schaermu@pm.me>
// SPDX-License-Identifier: MIT
package data

import (
	"encoding/json"
	"fmt"
	"net/url"
)

type StringBoolean bool

func (sb *StringBoolean) UnmarshalJSON(data []byte) error {
	switch string(data) {
	case "false", "null", `""`:
		*sb = false
	default:
		*sb = true
	}
	return nil
}

type WatchItem struct {
	LastChanged               int64         `json:"last_changed"`
	LastChecked               int64         `json:"last_checked"`
	LastError                 StringBoolean `json:"last_error"`
	Title                     string        `json:"title"`
	Url                       string        `json:"url"`
	CheckCount                int           `json:"check_count,omitempty"`
	FetchTime                 float64       `json:"fetch_time,omitempty"`
	NotificationAlertCount    int           `json:"notification_alert_count,omitempty"`
	LastCheckStatus           int           `json:"last_check_status,omitempty"`
	PriceData                 *PriceData    `json:"price,omitempty"`
	PageTitle                 string        `json:"page_title,omitempty"`
	Link                      string        `json:"link,omitempty"`
	Processor                 string        `json:"processor,omitempty"`
	Paused                    bool          `json:"paused"`
	NotificationMuted         bool          `json:"notification_muted"`
	ConsecutiveFilterFailures int           `json:"consecutive_filter_failures,omitempty"`
	HistoryN                  *int          `json:"history_n,omitempty"`
	RestockState              *RestockState `json:"processor_state_restock_diff,omitempty"`
}

type RestockState struct {
	InStock   *bool    `json:"in_stock"`
	Price     *float64 `json:"price"`
	Currency  string   `json:"currency"`
	LastPrice *float64 `json:"last_price"`
}

type PriceData struct {
	Price        *float64 `json:"price"`
	Currency     string   `json:"priceCurrency"`
	Availability string   `json:"availability"`
}

type SystemInfo struct {
	Version        string   `json:"version"`
	Uptime         float64  `json:"uptime"`
	WatchCount     int      `json:"watch_count"`
	OverdueWatches []string `json:"overdue_watches"`
	QueueSize      int      `json:"queue_size"`
	// nil means the field was absent (older instances), empty means `[]`.
	CheckingNow         []json.RawMessage `json:"checking_now"`
	FetchWorkers        *int              `json:"fetch_workers,omitempty"`
	TagCount            *int              `json:"tag_count,omitempty"`
	AllPaused           *bool             `json:"all_paused,omitempty"`
	AllMuted            *bool             `json:"all_muted,omitempty"`
	NewVersionAvailable *bool             `json:"new_version_available,omitempty"`
}

// GetMetrics returns the label values uuid, title, source. The title falls back
// to the page title and then the link, like changedetection.io's own display label.
func (w *WatchItem) GetMetrics(uuid string) ([]string, error) {
	rawURL := w.Link
	if rawURL == "" {
		rawURL = w.Url
	}
	u, err := url.ParseRequestURI(rawURL)
	if err != nil {
		return nil, err
	} else if u.Host == "" {
		return nil, fmt.Errorf("host is empty")
	}

	title := w.Title
	if title == "" {
		title = w.PageTitle
	}
	if title == "" {
		title = rawURL
	}
	return []string{uuid, title, u.Host}, nil
}
