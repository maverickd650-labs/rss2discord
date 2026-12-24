package rss

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/iotest"
)

const smallFeed = `<rss><channel><title>F</title><item><guid>1</guid><title>T</title></item></channel></rss>`

// What went wrong with the response takes precedence over what the parser made
// of it: with streaming, the parser meets a bad body first, or finishes a
// complete document ahead of the fault.
func TestParseBody_ReportsTransferFailuresOverParseResults(t *testing.T) {
	cut := errors.New("connection reset")
	padding := strings.Repeat(" ", maxFeedResponseBytes)
	for _, contentType := range []string{"text/xml", latin1Type} {
		for name, tc := range map[string]struct {
			body     io.Reader
			tooLarge bool
		}{
			"cut off inside the document":   {body: io.MultiReader(strings.NewReader(smallFeed[:40]), iotest.ErrReader(cut))},
			"cut off after the document":    {body: io.MultiReader(strings.NewReader(smallFeed), iotest.ErrReader(cut))},
			"over the cap inside a feed":    {body: strings.NewReader(`<rss><channel><title>` + padding), tooLarge: true},
			"over the cap after a feed":     {body: strings.NewReader(smallFeed + padding), tooLarge: true},
			"over the cap after broken XML": {body: strings.NewReader(`<rss></nope>` + padding), tooLarge: true},
		} {
			t.Run(contentType+"/"+name, func(t *testing.T) {
				entries, _, err := parseBody(tc.body, contentType)
				if _, isParse := errors.AsType[*ParseError](err); err == nil || isParse || entries != nil {
					t.Fatalf("got %d entries, err %T %v, want only the transfer failure", len(entries), err, err)
				}
				if _, tooLarge := errors.AsType[*ResponseTooLargeError](err); tooLarge != tc.tooLarge {
					t.Fatalf("err = %v, want too large = %v", err, tc.tooLarge)
				}
				if !tc.tooLarge && !errors.Is(err, cut) {
					t.Fatalf("err = %v, want %v", err, cut)
				}
			})
		}
	}
}

func TestParseBody_AcceptsABodyExactlyAtTheCap(t *testing.T) {
	body := smallFeed + strings.Repeat(" ", maxFeedResponseBytes-len(smallFeed))
	entries, title, err := parseBody(strings.NewReader(body), "text/xml")
	if err != nil || len(entries) != 1 || title != "F" {
		t.Fatalf("got %d entries, title %q, err %v", len(entries), title, err)
	}
}

// The parser stops at the root element's end tag, but the rest of the body is
// still read, so the connection is reused by the next poll.
func TestFetchEntries_ReusesTheConnection(t *testing.T) {
	remotes := map[string]bool{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		remotes[r.RemoteAddr] = true
		_, _ = io.WriteString(w, smallFeed+strings.Repeat("\n", 1<<20))
	}))
	defer srv.Close()
	c := NewClient(srv.Client())
	for range 3 {
		if _, err := c.FetchEntries(t.Context(), srv.URL, CacheValidators{}); err != nil {
			t.Fatal(err)
		}
	}
	if len(remotes) != 1 {
		t.Fatalf("3 fetches used %d connections, want 1", len(remotes))
	}
}
