package rss

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestParseRetryAfter(t *testing.T) {
	now := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		name, value string
		want        time.Duration
	}{
		{name: "missing"},
		{name: "blank", value: "  "},
		{name: "zero", value: "0"},
		{name: "seconds", value: "120", want: 2 * time.Minute},
		{name: "surrounding whitespace", value: " 120 ", want: 2 * time.Minute},
		{name: "exactly the cap", value: "86400", want: maxRetryAfter},
		{name: "above the cap", value: "86401", want: maxRetryAfter},
		{name: "overflows an int64", value: strings.Repeat("9", 40), want: maxRetryAfter},
		{name: "negative", value: "-5"},
		{name: "fractional", value: "1.5"},
		{name: "junk", value: "soon"},
		{name: "date", value: now.Add(time.Hour).Format(http.TimeFormat), want: time.Hour},
		{name: "past date", value: now.Add(-time.Hour).Format(http.TimeFormat)},
		{name: "far future date", value: now.AddDate(500, 0, 0).Format(http.TimeFormat), want: maxRetryAfter},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := parseRetryAfter(tc.value, now); got != tc.want {
				t.Fatalf("parseRetryAfter(%q) = %v, want %v", tc.value, got, tc.want)
			}
		})
	}
}

func TestFetchEntries_RetryAfterByStatus(t *testing.T) {
	for _, tc := range []struct {
		status int
		want   time.Duration
	}{
		{status: http.StatusTooManyRequests, want: time.Hour},
		{status: http.StatusServiceUnavailable, want: time.Hour},
		{status: http.StatusNotFound},
		{status: http.StatusInternalServerError},
	} {
		t.Run(http.StatusText(tc.status), func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Retry-After", "3600")
				w.WriteHeader(tc.status)
			}))
			defer srv.Close()

			_, err := NewClient(srv.Client()).FetchEntries(t.Context(), srv.URL, CacheValidators{})
			statusErr, ok := errors.AsType[*HTTPStatusError](err)
			if !ok {
				t.Fatalf("FetchEntries() error = %v, want *HTTPStatusError", err)
			}
			if statusErr.RetryAfter != tc.want {
				t.Fatalf("RetryAfter = %v, want %v", statusErr.RetryAfter, tc.want)
			}
		})
	}
}
