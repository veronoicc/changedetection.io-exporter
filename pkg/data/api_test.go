// SPDX-FileCopyrightText: 2024 Stefan Schärmeli <schaermu@pm.me>
// SPDX-License-Identifier: MIT
package data

import (
	"encoding/json"
	"slices"
	"testing"
)

func TestStringBoolean_ProperlyUnmarshals(t *testing.T) {
	sb := StringBoolean(false)
	err := sb.UnmarshalJSON([]byte("false"))
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
	if sb != false {
		t.Errorf("Expected false, got %v", sb)
	}

	sb = StringBoolean(true)
	err = sb.UnmarshalJSON([]byte("true"))
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
	if sb != true {
		t.Errorf("Expected true, got %v", sb)
	}
}

func TestStringBoolean_UnmarshalsAnyStringToTrue(t *testing.T) {
	sb := StringBoolean(true)
	err := sb.UnmarshalJSON([]byte("yehyehyeh foobar"))
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
	if sb != true {
		t.Errorf("Expected true, got %v", sb)
	}
}

func TestStringBoolean_NullAndEmptyAreFalse(t *testing.T) {
	for _, in := range []string{"null", `""`} {
		sb := StringBoolean(true)
		if err := sb.UnmarshalJSON([]byte(in)); err != nil {
			t.Errorf("Expected no error for %s, got %v", in, err)
		}
		if sb {
			t.Errorf("Expected false for %s, got true", in)
		}
	}
}

func TestWatchItem_GetMetrics(t *testing.T) {
	w := WatchItem{
		Title: "Test",
		Url:   "https://example.com",
	}
	metrics, err := w.GetMetrics("abc")
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
	expected := []string{"abc", "Test", "example.com"}
	if !slices.Equal(metrics, expected) {
		t.Errorf("Expected %v, got %v", expected, metrics)
	}
}

func TestWatchItem_GetMetrics_FallsBackToPageTitle(t *testing.T) {
	w := WatchItem{PageTitle: "Page", Url: "https://example.com"}
	metrics, err := w.GetMetrics("abc")
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if metrics[1] != "Page" {
		t.Errorf("Expected Page, got %v", metrics[1])
	}
}

func TestWatchItem_GetMetrics_FallsBackToUrl(t *testing.T) {
	w := WatchItem{Url: "https://example.com/path"}
	metrics, err := w.GetMetrics("abc")
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if metrics[1] != "https://example.com/path" {
		t.Errorf("Expected the url as title, got %v", metrics[1])
	}
}

func TestWatchItem_GetMetrics_PrefersLink(t *testing.T) {
	w := WatchItem{Url: "https://raw.example.com/", Link: "https://rendered.example.com/"}
	metrics, err := w.GetMetrics("abc")
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	expected := []string{"abc", "https://rendered.example.com/", "rendered.example.com"}
	if !slices.Equal(metrics, expected) {
		t.Errorf("Expected %v, got %v", expected, metrics)
	}
}

func TestWatchItem_GetMetrics_InvalidUri(t *testing.T) {
	w := WatchItem{
		Title: "Test",
		Url:   "foo-bar-is-not-a-uri",
	}
	_, err := w.GetMetrics("abc")
	if err == nil {
		t.Errorf("Expected error, got nil")
	}
}

func TestWatchItem_GetMetrics_EmptyHost(t *testing.T) {
	w := WatchItem{
		Title: "Test",
		Url:   "http://",
	}
	_, err := w.GetMetrics("abc")
	if err == nil {
		t.Errorf("Expected error, got nil")
	}
}

func TestWatchItem_GetMetrics_IgnoresDisabledLink(t *testing.T) {
	w := WatchItem{Title: "T", Url: "https://raw.example.com/", Link: "DISABLED"}
	m, err := w.GetMetrics("abc")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !slices.Equal(m, []string{"abc", "T", "raw.example.com"}) {
		t.Errorf("unexpected labels %v", m)
	}
}

func TestRestockState_FlexiblePrices(t *testing.T) {
	f := func(v float64) *float64 { return &v }
	tests := []struct {
		name, body  string
		price, last *float64
	}{
		{"numbers", `{"price":19.99,"last_price":5}`, f(19.99), f(5)},
		{"numeric string", `{"price":"19.99","last_price":" 5 "}`, f(19.99), f(5)},
		{"null", `{"price":null,"last_price":null}`, nil, nil},
		{"empty string", `{"price":"","last_price":""}`, nil, nil},
		{"non-numeric string", `{"price":"1.299,00","last_price":"x"}`, nil, nil},
		{"absent", `{}`, nil, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var rs RestockState
			if err := json.Unmarshal([]byte(tt.body), &rs); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			for _, c := range []struct{ got, want *float64 }{{rs.Price, tt.price}, {rs.LastPrice, tt.last}} {
				if (c.got == nil) != (c.want == nil) || (c.got != nil && *c.got != *c.want) {
					t.Errorf("got %v, want %v", c.got, c.want)
				}
			}
		})
	}
}
