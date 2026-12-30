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
		"a b.example.com",
	} {
		if hosts, err := ParseExtraHosts("ok.example.com," + entry); err == nil {
			t.Errorf("ParseExtraHosts accepted %q as %v", entry, hosts)
		}
	}
}

// TestPrepareRequest_ExtraHosts pins that an extra host widens the allowlist by
// exactly that host and port, and never relaxes HTTPS.
func TestPrepareRequest_ExtraHosts(t *testing.T) {
	const path = "/webhooks/1/" + prepareToken
	extra, err := ParseExtraHosts("chat.example.com,lan.example.com:8443")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		url  string
		want bool
	}{
		{"https://chat.example.com" + path, true},
		{"https://CHAT.example.com:443" + path, true},
		{"https://lan.example.com:8443" + path, true},
		{prepareURL, true},
		{"http://chat.example.com" + path, false},
		{"http://chat.example.com:443" + path, false},
		{"https://chat.example.com:8443" + path, false},
		{"https://lan.example.com" + path, false},
		{"https://evil.chat.example.com" + path, false},
		{"https://chat.example.com.evil.example" + path, false},
		{"https://chat.example.com@evil.example" + path, false},
	} {
		t.Run(tc.url, func(t *testing.T) {
			p, err := prepareRequest(tc.url, Message{Content: "hi"}, extra)
			if tc.want {
				if err != nil || p.target != tc.url {
					t.Fatalf("got target %q, err %v", p.target, err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), errNotAllowed) || strings.Contains(err.Error(), prepareToken) {
				t.Fatalf("want a token-free allowlist rejection, got %v", err)
			}
		})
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
