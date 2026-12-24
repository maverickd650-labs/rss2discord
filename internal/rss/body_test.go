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

const (
	xmlContentType = "text/xml"
	smallFeed      = `<rss><channel><title>F</title><item><guid>1</guid><title>T</title></item></channel></rss>`
)

// What went wrong with the response takes precedence over what the parser made
// of it: with streaming, the parser meets a bad body first, or finishes a
// complete document ahead of the fault.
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
		{name: "over the cap after a feed", body: smallFeed + padding[:maxFeedResponseBytes-len(smallFeed)+1], fault: io.EOF, want: tooLarge},
		{name: "over the cap after broken XML", body: `<rss></nope>` + padding, fault: io.EOF, want: tooLarge},
	}
	for _, tc := range cases {
		for _, contentType := range []string{xmlContentType, latin1Type} {
			t.Run(tc.name+"/"+contentType, func(t *testing.T) {
				body := io.MultiReader(strings.NewReader(tc.body), iotest.ErrReader(tc.fault))
				entries, title, err := parseBody(body, contentType)
				if tc.want == tooLarge {
					got, ok := err.(*ResponseTooLargeError)
					if !ok || got.Limit != tooLarge.Limit {
						t.Fatalf("error = %T %v, want size error with limit %d", err, err, tooLarge.Limit)
					}
				} else if err != tc.want {
					t.Fatalf("error = %T %v, want original transfer error %v", err, err, tc.want)
				}
				assertField(t, "entry count", len(entries), 0)
				assertField(t, "title", title, "")
			})
		}
	}
}

func TestParseBody_AcceptsABodyExactlyAtTheCap(t *testing.T) {
	body := smallFeed + strings.Repeat(" ", maxFeedResponseBytes-len(smallFeed))
	entries, title, err := parseBody(strings.NewReader(body), xmlContentType)
	if err != nil {
		t.Fatal(err)
	}
	assertField(t, "entry count", len(entries), 1)
	assertField(t, "title", title, "F")
}

// Finding the root reads ahead. Replay must preserve the prolog and all
// prefetched bytes, including the XML declaration when it selects the charset.
func TestParseBody_FragmentedXML(t *testing.T) {
	const prolog = `<?xml version="1.0" encoding="iso-8859-1"?><!-- feed metadata -->`
	for _, tc := range []struct {
		name string
		doc  string
	}{
		{"RSS", `<rss><channel><title>F</title><item><title>` + latin1Title + `</title></item></channel></rss>`},
		{"Atom", `<feed xmlns="` + atomNamespace + `"><title>F</title><entry><title>` + latin1Title + `</title></entry></feed>`},
		{"Atom without namespace", `<feed><title>F</title><entry><title>` + latin1Title + `</title></entry></feed>`},
		{"RDF", `<rdf:RDF xmlns:rdf="http://www.w3.org/1999/02/22-rdf-syntax-ns#" xmlns="` + rss10Namespace + `"><channel><title>F</title></channel><item><title>` + latin1Title + `</title></item></rdf:RDF>`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body := iotest.OneByteReader(strings.NewReader(prolog + tc.doc))
			entries, title, err := parseBody(body, xmlContentType)
			requireOneTitle(t, entries, err)
			assertField(t, "feed title", title, "F")
		})
	}
}

// The parser stops at the root element's end tag, but the rest of the body is
// still read, so the connection is reused by the next poll.
func TestFetchEntries_ReusesTheConnection(t *testing.T) {
	remotes := map[string]bool{}
	srv := httptest.NewTestServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		remotes[r.RemoteAddr] = true
		_, _ = io.WriteString(w, smallFeed+strings.Repeat("\n", 1<<20))
	}))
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
