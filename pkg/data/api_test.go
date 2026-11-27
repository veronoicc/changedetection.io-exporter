// SPDX-FileCopyrightText: 2024 Stefan Schärmeli <schaermu@pm.me>
// SPDX-License-Identifier: MIT
package data

import (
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

func TestWatchItem_GetMetrics_EmptyTitle(t *testing.T) {
	w := WatchItem{
		Url: "https://example.com",
	}
	_, err := w.GetMetrics("abc")
	if err == nil {
		t.Errorf("Expected error, got nil")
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
