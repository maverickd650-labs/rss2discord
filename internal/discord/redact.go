package discord

import (
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// redacted replaces a secret part of a webhook URL found in a server's text.
const redacted = "[redacted]"

// publicTargetPart matches the parts of a webhook URL that are not secret: the
// fixed words of the path and query, and short numbers (an API version or ID),
// whose removal would garble unrelated numbers such as error codes.
var publicTargetPart = regexp.MustCompile(`^(api|webhooks|v?[0-9]{1,9}|slack|github|wait|thread_id|true|false)$`)

// redactTarget removes the secret parts of the webhook URL target from detail,
// text the server chose: a server or proxy that echoes the request path would
// otherwise put the token into FeedGroup.Status, Events and logs. Every part is
// looked for in the original detail, and touching or overlapping matches share
// one marker, so one part can't hide another's match and the output stays
// within a constant factor of detail however many parts the URL has.
func redactTarget(detail, target string) string {
	secret := make([]bool, len(detail)) // per byte of detail
	for _, part := range secretParts(target) {
		markAll(secret, detail, part)
	}
	var out strings.Builder
	for i := range len(detail) {
		switch {
		case !secret[i]:
			out.WriteByte(detail[i])
		case i == 0 || !secret[i-1]:
			out.WriteString(redacted)
		}
	}
	return out.String()
}

// markAll sets mark for every byte of text covered by an occurrence of part,
// overlapping occurrences included.
func markAll(mark []bool, text, part string) {
	for from := 0; ; {
		i := strings.Index(text[from:], part)
		if i < 0 {
			return
		}
		from += i
		for j := range len(part) {
			mark[from+j] = true
		}
		from++
	}
}

// secretParts returns the distinct path segments and query parts of target,
// each both as sent and unescaped, except the publicTargetPart ones; the part
// in the token's position is always included, whatever it looks like.
func secretParts(target string) []string {
	parts := strings.FieldsFunc(target, func(r rune) bool { return strings.ContainsRune("/?&=#", r) })
	plain := unescapeAll(parts)
	var secrets []string
	for i := 2; i < len(parts); i++ { // skip the scheme and host
		isToken := strings.EqualFold(plain[i-2], "webhooks") // webhooks/{id}/{token}
		if isToken || !publicTargetPart.MatchString(plain[i]) {
			secrets = append(secrets, parts[i], plain[i])
		}
	}
	slices.Sort(secrets)
	return slices.Compact(secrets)
}

// unescapeAll percent-decodes each part, as a server's router reads it; one
// that isn't valid percent-encoding is kept as it is.
func unescapeAll(parts []string) []string {
	plain := make([]string, len(parts))
	for i, part := range parts {
		plain[i] = part
		if p, err := url.PathUnescape(part); err == nil {
			plain[i] = p
		}
	}
	return plain
}

// statusText is the status line's code and standard reason. The reason phrase
// the server sent is its own text, so it is never used.
func statusText(code int) string {
	return strings.TrimSpace(strconv.Itoa(code) + " " + http.StatusText(code))
}

// echoError is err with its text passed through redactTarget.
type echoError struct {
	text string
	err  error
}

func (e *echoError) Error() string { return e.text }
func (e *echoError) Unwrap() error { return e.err }

// redactEcho redacts err, a failed request's error: net/http quotes a malformed
// response in it. The cause stays reachable for classification.
func redactEcho(err error, target string) error {
	return &echoError{text: redactTarget(err.Error(), target), err: err}
}
