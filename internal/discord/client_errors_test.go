package discord

import (
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
	"testing/synctest"
	"time"
)

func TestSendMessage_SurfacesDiscordErrorDetail(t *testing.T) {
	webhookURL, httpClient := newWebhookServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"message":"Invalid Webhook Token","code":50027}`))
	}))

	c := NewClient(webhookURL, WithHTTPClient(httpClient))
	err := c.SendMessageText(t.Context(), "hello")
	if err == nil {
		t.Fatal("expected error for 400 response, got nil")
	}
	for _, want := range []string{"400", "Invalid Webhook Token", "50027"} {
		if !strings.Contains(err.Error(), want) {
			t.Fatalf("expected error to contain %q, got %q", want, err.Error())
		}
	}
}

func TestSendMessage_ErrorWithoutBodyStillReturnsStatus(t *testing.T) {
	webhookURL, httpClient := newWebhookServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))

	c := NewClient(webhookURL, WithHTTPClient(httpClient))
	err := c.SendMessageText(t.Context(), "hello")
	if err == nil {
		t.Fatal("expected error for 500 response, got nil")
	}
	if !strings.Contains(err.Error(), "500") {
		t.Fatalf("expected error to contain status 500, got %q", err.Error())
	}
}

func TestSendMessage_RespectsTimeout(t *testing.T) {
	// The handler's sleep and the client's timeout both run on the bubble's
	// fake clock, so this is instant and deterministic. The in-memory server
	// has to be created inside the bubble to be part of it.
	synctest.Test(t, func(t *testing.T) {
		webhookURL, httpClient := newWebhookServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			time.Sleep(100 * time.Millisecond)
			w.WriteHeader(http.StatusNoContent)
		}))

		client := httpClient
		client.Timeout = 10 * time.Millisecond
		c := NewClient(webhookURL, WithHTTPClient(client))
		err := c.SendMessageText(t.Context(), "hello")
		if err == nil {
			t.Fatal("expected timeout-related error, got nil")
		}
	})
}

// TestSendMessage_RedactsEchoedWebhookURL pins that a server or proxy echoing
// the request in its error body can't put the webhook token into the error.
func TestSendMessage_RedactsEchoedWebhookURL(t *testing.T) {
	const escaped, plain = "SUPER%2FSECRET-TOKEN", "SUPER/SECRET-TOKEN"
	for _, tc := range []struct{ name, body, want string }{
		{"in the message", `{"message":"Cannot POST /api/webhooks/1/` + escaped + `","code":"NOT_FOUND"}`, "(code NOT_FOUND)"},
		{"unescaped", `{"message":"no webhook ` + plain + `"}`, "no webhook [redacted]"},
		{"in the code", `{"message":"bad","code":"` + escaped + `"}`, "bad (code [redacted])"},
		{"in the message with a numeric code", `{"message":"/webhooks/1/` + escaped + `","code":10015}`, "(code 10015)"},
		{"not echoed", `{"message":"Unknown webhook.","code":"UNKNOWN_WEBHOOK"}`, "Unknown webhook. (code UNKNOWN_WEBHOOK)"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			httpClient := &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
				return &http.Response{StatusCode: 404, Status: "404 Not Found", Body: io.NopCloser(strings.NewReader(tc.body))}, nil
			})}
			c := NewClient("https://discord.com/api/webhooks/1/"+escaped, WithHTTPClient(httpClient))
			err := c.SendMessageText(t.Context(), "hi")
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("got %v, want it to contain %q", err, tc.want)
			}
			if strings.Contains(err.Error(), escaped) || strings.Contains(err.Error(), plain) {
				t.Fatalf("error leaks the webhook token: %v", err)
			}
		})
	}
}

// TestSendMessage_RedactsEchoOutsideBody pins that neither a custom reason
// phrase nor a malformed response, which net/http quotes, leaks the token.
func TestSendMessage_RedactsEchoOutsideBody(t *testing.T) {
	const token = "SECRET-TOKEN"
	cause := errors.New(`malformed HTTP response "/api/webhooks/1/` + token + `"`)
	for _, tc := range []struct {
		name string
		resp *http.Response
		err  error
		want string
	}{
		{"reason phrase", &http.Response{StatusCode: 404, Status: "404 /webhooks/1/" + token, Body: http.NoBody}, nil, "returned 404 Not Found"},
		{"unknown code", &http.Response{StatusCode: 599, Status: "599 " + token, Body: http.NoBody}, nil, "returned 599"},
		{"malformed response", nil, cause, `malformed HTTP response "/api/webhooks/1/[redacted]"`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			httpClient := &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) { return tc.resp, tc.err })}
			c := NewClient("https://discord.com/api/webhooks/1/"+token, WithHTTPClient(httpClient))
			err := c.SendMessageText(t.Context(), "hi")
			if err == nil || !strings.HasSuffix(err.Error(), tc.want) || strings.Contains(err.Error(), token) {
				t.Fatalf("got %v, want it to end in %q without the token", err, tc.want)
			}
			if tc.err != nil && !errors.Is(err, tc.err) {
				t.Fatalf("got %v, want its cause to stay reachable", err)
			}
		})
	}
}

// TestRedactTarget_ShortTokens pins that a token is redacted whatever its
// length, since a Discord-compatible server may issue short ones.
func TestRedactTarget_ShortTokens(t *testing.T) {
	for _, tc := range []struct{ target, detail, want string }{
		{"https://chat.example.com/webhooks/1/TOKEN", ": Cannot POST /webhooks/1/TOKEN (code 10015)", ": Cannot POST /webhooks/1/[redacted] (code 10015)"},
		{"https://chat.example.com/api/v10/webhooks/1/xyz?thread_id=5", ": /api/v10/webhooks/1/xyz?thread_id=5", ": /api/v10/webhooks/1/[redacted]?thread_id=5"},
		{"https://chat.example.com/webhooks/1/12345", ": Cannot POST /webhooks/1/12345", ": Cannot POST /webhooks/1/[redacted]"},
		{"https://chat.example.com/api/%77ebhooks/1/12345", ": Cannot POST /api/webhooks/1/12345", ": Cannot POST /api/webhooks/1/[redacted]"},
		{"https://chat.example.com/webhooks/1/%31234", ": /webhooks/1/%31234 or /webhooks/1/1234", ": /webhooks/1/[redacted] or /webhooks/1/[redacted]"},
		{"https://chat.example.com/webhooks/1/api/slack", ": no api/slack", ": no [redacted]/slack"},
		{"https://chat.example.com/hook?key=k9", ": bad key k9", ": bad [redacted] [redacted]"},
		{"https://chat.example.com/hook?k=k9secret", ": bad key k9secret", ": bad [redacted]ey [redacted]"},
		{"https://chat.example.com/aa", ": aaa", ": [redacted]"},
		{"https://chat.example.com" + strings.Repeat("/d", 1000), ": bad", ": ba[redacted]"},
		{"https://chat.example.com", ": no path", ": no path"},
	} {
		if got := redactTarget(tc.detail, tc.target); got != tc.want {
			t.Errorf("redactTarget(%q, %q) = %q, want %q", tc.detail, tc.target, got, tc.want)
		}
	}
}
