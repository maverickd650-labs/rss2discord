package rss

import (
	"net/http"
	"strings"
	"time"
)

// maxRetryAfter is the ceiling for the wait taken from a feed's Retry-After
// header. The header is untrusted, and a mistaken value (a date years ahead)
// would otherwise silence the feed until its FeedGroup is edited. A day still
// covers a server that enforces a daily request limit.
const maxRetryAfter = 24 * time.Hour

// retryAfter is how long resp asks to be left alone, as of now, in
// [0, maxRetryAfter]. It reads Retry-After only on the two statuses that say
// "come back later" (429 and 503); any other status, and a missing, malformed
// or already elapsed value, is no request to wait: 0.
func retryAfter(resp *http.Response, now time.Time) time.Duration {
	if resp.StatusCode != http.StatusTooManyRequests && resp.StatusCode != http.StatusServiceUnavailable {
		return 0
	}
	return parseRetryAfter(resp.Header.Get("Retry-After"), now)
}

// parseRetryAfter parses both forms RFC 9110 allows: a whole number of seconds
// or an HTTP date.
func parseRetryAfter(value string, now time.Time) time.Duration {
	value = strings.TrimSpace(value)
	if value == "" {
		return 0
	}
	if strings.Trim(value, "0123456789") == "" {
		// Accumulated against the cap, so no digit string can overflow.
		var wait time.Duration
		for _, digit := range value {
			wait = wait*10 + time.Duration(digit-'0')*time.Second
			if wait >= maxRetryAfter {
				return maxRetryAfter
			}
		}
		return wait
	}
	at, err := http.ParseTime(value)
	if err != nil {
		return 0
	}
	return min(max(at.Sub(now), 0), maxRetryAfter)
}
