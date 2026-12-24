/*
Copyright 2026.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package rss

import "io"

// parseBody parses a feed response's body, whose Content-Type header is
// contentType, into its entries and title. The document is decoded while it
// downloads, so only the entries are held in memory and not the raw response
// as well. The exception is a response whose header names a non-UTF-8 charset:
// whether that applies depends on the whole body (see utf8FromHeader), so it is
// read first.
//
// The body is always read to its end, whatever the parser made of it: a body
// over the size cap or cut off by the network is reported as that rather than
// as the parse failure it may also cause, even when the excess follows a
// complete document, and a fully read body lets its connection be reused.
func parseBody(body io.Reader, contentType string) ([]Entry, string, error) {
	capped := &cappedReader{r: body, remaining: maxFeedResponseBytes}

	if headerCharset(contentType) != "" {
		data, err := io.ReadAll(capped)
		if err != nil {
			return nil, "", err
		}
		return parseFeed(utf8FromHeader(data, contentType))
	}

	entries, title, parseErr := parseFeedFrom(capped)
	if _, err := io.Copy(io.Discard, capped); err != nil {
		return nil, "", err
	}
	return entries, title, parseErr
}

// cappedReader reads from r until more than its allowance has arrived, then
// fails with a *ResponseTooLargeError. Its error is sticky, so parseBody still
// finds a failure that the XML decoder ran into first.
type cappedReader struct {
	r io.Reader
	// remaining is how many more bytes may be read; negative once exceeded.
	remaining int64
	err       error
}

func (c *cappedReader) Read(p []byte) (int, error) {
	if c.err != nil {
		return 0, c.err
	}
	n, err := c.r.Read(p)
	c.remaining -= int64(n)
	if c.remaining < 0 {
		c.err = &ResponseTooLargeError{Limit: maxFeedResponseBytes}
		return 0, c.err
	}
	c.err = err
	return n, err
}
