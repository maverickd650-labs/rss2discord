package discord

import (
	"maps"
	"net/http"
	"slices"
	"strings"
	"testing"
)

func TestParseExtraHosts(t *testing.T) {
	for _, tc := range []struct {
		name, list string
		want       []string
	}{
		{name: "empty"},
		{name: "only blanks", list: " , ,"},
		{name: "default port", list: "api.fluxer.app", want: []string{"api.fluxer.app:443"}},
		{
			name: "several, trimmed and lowercased", list: " Chat.Example.com:8443 ,api.fluxer.app",
			want: []string{"api.fluxer.app:443", "chat.example.com:8443"},
		},
		{name: "highest port", list: "chat.example.com:65535", want: []string{"chat.example.com:65535"}},
		{name: "addresses", list: "192.168.1.20,[fd00::5]:8443", want: []string{"192.168.1.20:443", "[fd00::5]:8443"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			hosts, err := ParseExtraHosts(tc.list)
			if err != nil {
				t.Fatal(err)
			}
			if got := slices.Sorted(maps.Keys(hosts)); !slices.Equal(got, tc.want) {
				t.Fatalf("ParseExtraHosts(%q) = %v, want %v", tc.list, got, tc.want)
			}
		})
	}
}

func TestParseExtraHosts_RejectsWhatCouldNeverMatch(t *testing.T) {
	for _, entry := range []string{
		"https://chat.example.com", "chat.example.com/api", "*.example.com", "*", "chat.example.com:", ":8443",
		"chat.example.com:https", "user@chat.example.com", "chat.example.com?x=1", "chat.example.com#x", "chat.example.com.",
		"a b.example.com", "chat.example.com:0", "chat.example.com:65536", "chat.example.com:0443",
	} {
		if hosts, err := ParseExtraHosts("ok.example.com," + entry); err == nil {
			t.Errorf("ParseExtraHosts accepted %q as %v", entry, hosts)
		}
	}
}

const extraHostPath = "/webhooks/1/" + prepareToken

func testExtraHosts(t *testing.T) ExtraHosts {
	t.Helper()
	extra, err := ParseExtraHosts("chat.example.com,lan.example.com:8443")
	if err != nil {
		t.Fatal(err)
	}
	return extra
}

func TestPrepareRequest_AcceptsExtraHosts(t *testing.T) {
	extra := testExtraHosts(t)
	for _, target := range []string{
		"https://chat.example.com" + extraHostPath,
		"https://CHAT.example.com:443" + extraHostPath,
		"https://lan.example.com:8443" + extraHostPath,
		prepareURL, // Discord's own hosts stay allowed
	} {
		p, err := prepareRequest(target, Message{Content: "hi"}, extra)
		if err != nil || p.target != target {
			t.Errorf("%s: got target %q, err %v", target, p.target, err)
		}
	}
}

// TestPrepareRequest_RejectsBeyondExtraHosts pins that an extra host widens the
// allowlist by exactly that host and port, and never relaxes HTTPS.
func TestPrepareRequest_RejectsBeyondExtraHosts(t *testing.T) {
	extra := testExtraHosts(t)
	for _, origin := range []string{
		"http://chat.example.com",
		"http://chat.example.com:443",
		"https://chat.example.com:8443",
		"https://lan.example.com",
		"https://evil.chat.example.com",
		"https://chat.example.com.evil.example",
		"https://chat.example.com@evil.example",
	} {
		_, err := prepareRequest(origin+extraHostPath, Message{Content: "hi"}, extra)
		if err == nil || !strings.Contains(err.Error(), errNotAllowed) {
			t.Errorf("%s: want an allowlist rejection, got %v", origin, err)
			continue
		}
		if strings.Contains(err.Error(), prepareToken) {
			t.Errorf("%s: error leaks the webhook token: %v", origin, err)
		}
	}
}

func TestSendMessage_ExtraHostsAreOptIn(t *testing.T) {
	const webhookURL = "https://chat.example.com/webhooks/1/token"
	httpClient, requests := stubClient(t, http.StatusNoContent, nil)
	if err := NewClient(webhookURL, WithHTTPClient(httpClient)).SendMessageText(t.Context(), "no"); err == nil {
		t.Error("sent to a host that was not allowed")
	}
	extra, err := ParseExtraHosts("chat.example.com")
	if err != nil {
		t.Fatal(err)
	}
	c := NewClient(webhookURL, WithHTTPClient(httpClient), WithExtraHosts(extra))
	if err := c.SendMessageText(t.Context(), "yes"); err != nil {
		t.Fatal(err)
	}
	if len(*requests) != 1 {
		t.Fatalf("got %d requests, want only the allowed one", len(*requests))
	}
}
