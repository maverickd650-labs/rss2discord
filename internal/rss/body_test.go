package rss

import (
	"errors"
	"fmt"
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
// complete document ahead of the fault. The errors are compared by their exact
// text, which a *ParseError wrapping them would prefix.
func TestParseBody_ReportsTransferFailuresOverParseResults(t *testing.T) {
	cut := errors.New("connection reset")
	tooLarge := &ResponseTooLargeError{Limit: maxFeedResponseBytes}
	padding := strings.Repeat(" ", maxFeedResponseBytes)
	cases := []struct {
		name string
		body string
		// fault is what reading past body's text returns.
		fault error
		want  error
	}{
		{name: "cut off inside the document", body: smallFeed[:40], fault: cut, want: cut},
		{name: "cut off after the document", body: smallFeed, fault: cut, want: cut},
		{name: "over the cap inside a feed", body: `<rss><channel><title>` + padding, fault: io.EOF, want: tooLarge},
		{name: "over the cap after a feed", body: smallFeed + padding, fault: io.EOF, want: tooLarge},
		{name: "over the cap after broken XML", body: `<rss></nope>` + padding, fault: io.EOF, want: tooLarge},
	}
	for _, tc := range cases {
		for _, contentType := range []string{"text/xml", latin1Type} {
			t.Run(tc.name+"/"+contentType, func(t *testing.T) {
				body := io.MultiReader(strings.NewReader(tc.body), iotest.ErrReader(tc.fault))
				entries, _, err := parseBody(body, contentType)
				assertField(t, "error", fmt.Sprint(err), tc.want.Error())
				assertField(t, "entry count", len(entries), 0)
			})
		}
	}
}

func TestParseBody_AcceptsABodyExactlyAtTheCap(t *testing.T) {
	body := smallFeed + strings.Repeat(" ", maxFeedResponseBytes-len(smallFeed))
	entries, title, err := parseBody(strings.NewReader(body), "text/xml")
	if err != nil {
		t.Fatal(err)
	}
	assertField(t, "entry count", len(entries), 1)
	assertField(t, "title", title, "F")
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
