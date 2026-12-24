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

package controller

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/prometheus/client_golang/prometheus/testutil"

	"github.com/maverickd650-labs/rss2discord/api/v1beta1"
	"github.com/maverickd650-labs/rss2discord/internal/discord"
	"github.com/maverickd650-labs/rss2discord/internal/rss"
)

const messageContent = "hello"

func TestNewDiscordClientBuilder_DefaultHTTPClient(t *testing.T) {
	discordServer := NewMockDiscordServer(t)
	previous := http.DefaultTransport
	http.DefaultTransport = discordServer.server.Client().Transport
	t.Cleanup(func() { http.DefaultTransport = previous })

	sender := NewDiscordClientBuilder(nil)(discordServer.URL())
	if err := sender.SendMessage(t.Context(), discord.Message{Content: messageContent}); err != nil {
		t.Fatalf("SendMessage() error = %v, want nil", err)
	}
	if got := discordServer.MessageCount(); got != 1 {
		t.Fatalf("MessageCount() = %d, want 1 through the default HTTP client", got)
	}
}

func TestNewDiscordClientBuilder_SharesHTTPClientAndRateLimiter(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		discordServer := NewMockDiscordServer(t)
		discordServer.FailNextRequestsRateLimited(1, "60")

		build := NewDiscordClientBuilder(discordServer.server.Client())
		first, second := build(discordServer.URL()), build(discordServer.URL())

		if _, ok := errors.AsType[*discord.RateLimitError](first.SendMessage(t.Context(), discord.Message{Content: "first"})); !ok {
			t.Fatal("first SendMessage() did not return *discord.RateLimitError")
		}
		if _, ok := errors.AsType[*discord.RateLimitError](second.SendMessage(t.Context(), discord.Message{Content: "second"})); !ok {
			t.Fatal("second SendMessage() did not return shared *discord.RateLimitError")
		}
		if got := discordServer.DeliveryAttempts(); got != 1 {
			t.Fatalf("DeliveryAttempts() = %d, want 1; second client must share the first client's cooldown", got)
		}
		if got := discordServer.MessageCount(); got != 0 {
			t.Fatalf("MessageCount() during cooldown = %d, want 0", got)
		}

		time.Sleep(time.Minute)
		if err := second.SendMessage(t.Context(), discord.Message{Content: messageContent}); err != nil {
			t.Fatalf("second SendMessage() after shared cooldown = %v, want nil", err)
		}
		if got := discordServer.DeliveryAttempts(); got != 2 {
			t.Fatalf("DeliveryAttempts() after cooldown = %d, want 2", got)
		}
		if got := discordServer.MessageCount(); got != 1 {
			t.Fatalf("MessageCount() after cooldown = %d, want 1", got)
		}
	})
}

// fakeSender is a MessageSender that replays scripted results, one per call,
// repeating the last once the script runs out.
type fakeSender struct {
	results []error
	sent    []discord.Message
}

func (f *fakeSender) SendMessage(_ context.Context, msg discord.Message) error {
	f.sent = append(f.sent, msg)
	i := len(f.sent) - 1
	if len(f.results) == 0 {
		return nil
	}
	if i >= len(f.results) {
		i = len(f.results) - 1
	}
	return f.results[i]
}

// fakeFetcher is a FeedFetcher that returns a fixed result and records what it
// was asked for.
type fakeFetcher struct {
	result     rss.FetchResult
	err        error
	gotURL     string
	gotCache   rss.CacheValidators
	fetchCalls int
}

func (f *fakeFetcher) FetchEntries(_ context.Context, url string, validators rss.CacheValidators) (rss.FetchResult, error) {
	f.fetchCalls++
	f.gotURL, f.gotCache = url, validators
	return f.result, f.err
}

// assertSampleCounts fails unless the group's request-duration histogram holds
// exactly the wanted number of send and fetch observations.
func assertSampleCounts(t *testing.T, key seriesKey, send, fetch uint64) {
	t.Helper()
	if got := histogramSampleCount(t, key, operationSend); got != send {
		t.Fatalf("send sample count = %d, want %d", got, send)
	}
	if got := histogramSampleCount(t, key, operationFetch); got != fetch {
		t.Fatalf("fetch sample count = %d, want %d", got, fetch)
	}
}

func TestTimedSender_ObservesOncePerCallAndPassesErrorsThrough(t *testing.T) {
	boom := errors.New(testBoom)
	rateLimited := &discord.RateLimitError{RetryAfter: time.Second}

	cases := []struct {
		name string
		err  error
	}{
		{name: "success"},
		{name: "error", err: boom},
		{name: "throttled", err: rateLimited},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ns, name := "ports-timed-sender-"+tc.name, "fg-timed-sender-"+tc.name
			forgetMetricsAfter(t, ns, name)

			inner := &fakeSender{results: []error{tc.err}}
			sender := newTimedSender(inner, ns, name)

			err := sender.SendMessage(t.Context(), discord.Message{Content: messageContent})
			if !errors.Is(err, tc.err) {
				t.Fatalf("SendMessage error = %v, want %v", err, tc.err)
			}
			if len(inner.sent) != 1 || inner.sent[0].Content != messageContent {
				t.Fatalf("inner received %+v, want the one message passed in", inner.sent)
			}
			assertSampleCounts(t, groupKey(ns, name), 1, 0)

			_ = sender.SendMessage(t.Context(), discord.Message{})
			assertSampleCounts(t, groupKey(ns, name), 2, 0)
		})
	}
}

// assertSameFetchShape fails unless got carries the same NotModified flag and
// entry count as want.
func assertSameFetchShape(t *testing.T, got, want rss.FetchResult) {
	t.Helper()
	if got.NotModified != want.NotModified || len(got.Entries) != len(want.Entries) {
		t.Fatalf("FetchEntries result = %+v, want %+v", got, want)
	}
}

func TestTimedFetcher_ObservesOncePerCallAndPassesResultsThrough(t *testing.T) {
	boom := errors.New(testBoom)
	cases := []struct {
		name   string
		result rss.FetchResult
		err    error
	}{
		{name: "success", result: oneEntryFetch()},
		{name: "not_modified", result: rss.FetchResult{NotModified: true}},
		{name: "error", err: boom},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ns, name := "ports-timed-fetcher-"+tc.name, "fg-timed-fetcher-"+tc.name
			forgetMetricsAfter(t, ns, name)

			inner := &fakeFetcher{result: tc.result, err: tc.err}
			fetcher := newTimedFetcher(inner, ns, name)
			validators := rss.CacheValidators{ETag: "etag", LastModified: "lm"}

			got, err := fetcher.FetchEntries(t.Context(), exampleFeedURL, validators)
			if !errors.Is(err, tc.err) {
				t.Fatalf("FetchEntries error = %v, want %v", err, tc.err)
			}
			assertSameFetchShape(t, got, tc.result)
			if inner.gotURL != exampleFeedURL || inner.gotCache != validators {
				t.Fatalf("inner called with (%q, %+v), want the arguments passed in", inner.gotURL, inner.gotCache)
			}
			assertSampleCounts(t, groupKey(ns, name), 0, 1)
		})
	}
}

// assertOutcomeCountIsOne fails unless feedOperationsTotal for the group's
// example feed holds exactly one count for outcome.
func assertOutcomeCountIsOne(t *testing.T, ns, name, outcome string) {
	t.Helper()
	if got := testutil.ToFloat64(feedOperationsTotal.WithLabelValues(ns, name, testFeedName(exampleFeedURL), outcome)); got != 1 {
		t.Fatalf("feedOperationsTotal{outcome=%q} = %v, want 1", outcome, got)
	}
}

// processFailingSend runs processFeed over one entry whose send fails with
// sendErr, after configure has adjusted the group's spec.
func processFailingSend(t *testing.T, ns, name string, sendErr error, configure func(*v1beta1.FeedGroup)) (*v1beta1.FeedGroup, v1beta1.FeedSpec, attemptVerdict) {
	t.Helper()
	fg, feed := newMetricsFeedGroup(ns, name, "")
	configure(fg)
	sender := &fakeSender{results: []error{sendErr}}
	return fg, feed, processFeed(t.Context(), testRun(t, fg, feed, oneEntryFetch(), nil, sender))
}

// TestProcessFeed_FakeSenderRateLimited asserts a 429 from the sender yields a
// verdict carrying the Retry-After and leaves the entry unsent.
func TestProcessFeed_FakeSenderRateLimited(t *testing.T) {
	ns, name := "ports-fake-429", "fg-fake-429"

	fg, feed := newMetricsFeedGroup(ns, name, "")
	sender := &fakeSender{results: []error{&discord.RateLimitError{RetryAfter: 7 * time.Second}}}

	verdict := processFeed(t.Context(), testRun(t, fg, feed, oneEntryFetch(), nil, sender))

	if verdict.retryAfter != 7*time.Second {
		t.Fatalf("verdict.retryAfter = %v, want 7s", verdict.retryAfter)
	}
	if len(sender.sent) != 1 {
		t.Fatalf("sender called %d times, want 1", len(sender.sent))
	}
	if got := feedStatusFor(fg, feed.Name).LastSent; len(got) != 0 {
		t.Fatalf("LastSent = %v, want the entry left unsent", got)
	}
	assertOutcomeCountIsOne(t, ns, name, outcomeRateLimited)
}

// TestProcessFeed_FakeSenderServerError asserts a 5xx counts a retry, asks for
// one, and records the classified send_error outcome.
func TestProcessFeed_FakeSenderServerError(t *testing.T) {
	ns, name := "ports-fake-5xx", "fg-fake-5xx"

	fg, feed, verdict := processFailingSend(t, ns, name,
		&discord.HTTPStatusError{StatusCode: 503, Status: "503 Service Unavailable"},
		func(fg *v1beta1.FeedGroup) { fg.Spec.Retries = new(int32(3)) })

	if !verdict.retry {
		t.Fatal("verdict.retry = false, want a transient send failure to ask for a retry")
	}
	fs := feedStatusFor(fg, feed.Name)
	if fs.RetryCount != 1 {
		t.Fatalf("RetryCount = %d, want 1", fs.RetryCount)
	}
	if fs.BackoffUntil != nil {
		t.Fatalf("BackoffUntil = %v, want none for a transient failure", fs.BackoffUntil)
	}
	if len(fs.LastSent) != 0 {
		t.Fatalf("LastSent = %v, want the entry left unsent", fs.LastSent)
	}
	assertOutcomeCountIsOne(t, ns, name, sendErrorOutcome(classServerError))
}

// TestProcessFeed_FakeSenderPermanentClientError asserts a permanent 4xx backs
// the feed off at once and does not ask for a prompt retry.
func TestProcessFeed_FakeSenderPermanentClientError(t *testing.T) {
	ns, name := "ports-fake-4xx", "fg-fake-4xx"

	fg, feed, verdict := processFailingSend(t, ns, name,
		&discord.HTTPStatusError{StatusCode: 400, Status: "400 Bad Request"},
		func(fg *v1beta1.FeedGroup) { fg.Spec.RetryInterval = "5m" })

	if verdict.retry {
		t.Fatal("verdict.retry = true, want a permanent failure to back off instead")
	}
	fs := feedStatusFor(fg, feed.Name)
	if fs.RetryCount != 1 {
		t.Fatalf("RetryCount = %d, want 1", fs.RetryCount)
	}
	// RetryCount 1 backs off 5m * 2^1 = 10m from the run's clock.
	if want := nextBackoffUntil(testReconcileInstant, 10*time.Minute); !fs.BackoffUntil.Equal(want) {
		t.Fatalf("BackoffUntil = %v, want %v", fs.BackoffUntil, want)
	}
	assertOutcomeCountIsOne(t, ns, name, sendErrorOutcome(classClientError))
}

// TestProcessFeed_FakeSenderSuccess asserts a nil send marks the entry sent.
func TestProcessFeed_FakeSenderSuccess(t *testing.T) {
	ns, name := "ports-fake-ok", "fg-fake-ok"

	fg, feed := newMetricsFeedGroup(ns, name, "")
	sender := &fakeSender{}

	verdict := processFeed(t.Context(), testRun(t, fg, feed, oneEntryFetch(), nil, sender))

	if verdict.retry || verdict.retryAfter != 0 {
		t.Fatalf("verdict = %+v, want none", verdict)
	}
	if len(sender.sent) != 1 {
		t.Fatalf("sender called %d times, want 1", len(sender.sent))
	}
	assertOutcomeCountIsOne(t, ns, name, outcomeSent)
}

// gatedFetcher is a FeedFetcher whose fetch of a URL returns once the test
// opens that URL's gate, or the context is cancelled. Its result's title is the
// requested URL.
type gatedFetcher struct {
	gates  map[string]chan struct{}
	errFor map[string]error

	mu       sync.Mutex
	started  []string
	cache    map[string]rss.CacheValidators
	inFlight int
}

func newGatedFetcher(feeds []v1beta1.FeedSpec) *gatedFetcher {
	f := &gatedFetcher{
		gates:  make(map[string]chan struct{}, len(feeds)),
		errFor: make(map[string]error),
		cache:  make(map[string]rss.CacheValidators, len(feeds)),
	}
	for _, feed := range feeds {
		f.gates[feed.URL] = make(chan struct{})
	}
	return f
}

func (f *gatedFetcher) FetchEntries(ctx context.Context, url string, validators rss.CacheValidators) (rss.FetchResult, error) {
	f.mu.Lock()
	f.started = append(f.started, url)
	f.cache[url] = validators
	f.inFlight++
	f.mu.Unlock()
	defer func() {
		f.mu.Lock()
		f.inFlight--
		f.mu.Unlock()
	}()
	select {
	case <-f.gates[url]:
		return rss.FetchResult{FeedTitle: url}, f.errFor[url]
	case <-ctx.Done():
		return rss.FetchResult{}, ctx.Err()
	}
}

// counts reports how many fetches have started and how many are still running.
func (f *gatedFetcher) counts() (started, inFlight int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.started), f.inFlight
}

// fetchGroup returns a FeedGroup with n distinctly named feeds and its
// statuses initialised.
func fetchGroup(n int) (*v1beta1.FeedGroup, []v1beta1.FeedSpec) {
	feeds := make([]v1beta1.FeedSpec, n)
	for i := range feeds {
		feeds[i].URL = fmt.Sprintf("https://example.com/feed-%d.xml", i)
		feeds[i].Name = testFeedName(feeds[i].URL)
	}
	fg := &v1beta1.FeedGroup{}
	fg.Spec.Feeds = feeds
	ensureFeedStatuses(fg)
	return fg, feeds
}

// assertFetchOf fails unless feed is the one at wantURL and o is the outcome f
// returned for it.
func (f *gatedFetcher) assertFetchOf(t *testing.T, wantURL string, feed v1beta1.FeedSpec, o fetchOutcome) {
	t.Helper()
	if feed.URL != wantURL {
		t.Fatalf("yielded feed %q, want %q (input order)", feed.URL, wantURL)
	}
	if o.result.FeedTitle != feed.URL {
		t.Fatalf("feed %q came with the outcome of %q", feed.URL, o.result.FeedTitle)
	}
	if wantErr := f.errFor[wantURL]; !errors.Is(o.err, wantErr) {
		t.Fatalf("feed %q err = %v, want %v", feed.URL, o.err, wantErr)
	}
}

// Outcomes arrive in input order even when the first feed is the slowest, and
// no more than maxConcurrentFetches feeds are ever started but not yet handled:
// a finished fetch keeps its place until the caller is done with its feed, so
// the entries held in memory are bounded, not just the open connections.
func TestFetchInOrder_BoundsFeedsNotYetHandled(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		const (
			n       = maxConcurrentFetches*2 + 5
			failing = 3
		)
		fg, feeds := fetchGroup(n)
		f := newGatedFetcher(feeds)
		f.errFor[feeds[failing].URL] = errors.New(testBoom)
		for _, feed := range feeds[1:] {
			close(f.gates[feed.URL])
		}
		go func() {
			synctest.Wait()
			if started, inFlight := f.counts(); started != maxConcurrentFetches || inFlight != 1 {
				t.Errorf("behind a slow first feed: %d started, %d running, want %d and 1", started, inFlight, maxConcurrentFetches)
			}
			close(f.gates[feeds[0].URL])
		}()

		handled := 0
		for feed, o := range fetchInOrder(t.Context(), f, fg, feeds) {
			f.assertFetchOf(t, feeds[handled].URL, feed, o)
			synctest.Wait()
			if started, _ := f.counts(); started != min(handled+maxConcurrentFetches, n) {
				t.Fatalf("%d fetches started while handling feed %d, want %d", started, handled, min(handled+maxConcurrentFetches, n))
			}
			handled++
		}
		if handled != n {
			t.Fatalf("handled %d feeds, want %d", handled, n)
		}
	})
}

func TestFetchInOrder_PassesValidatorsByFeedNameAcrossWindows(t *testing.T) {
	fg, feeds := fetchGroup(maxConcurrentFetches + 2)
	want := make(map[string]rss.CacheValidators, len(feeds))
	for i, feed := range feeds {
		if i == 1 {
			continue // A feed with no previous validators still gets fetched.
		}
		validators := rss.CacheValidators{
			ETag:         fmt.Sprintf(`"tag-%d"`, i),
			LastModified: time.Date(2026, 1, 1, 0, i, 0, 0, time.UTC).Format(http.TimeFormat),
		}
		status := feedStatusFor(fg, feed.Name)
		status.ETag, status.LastModified = validators.ETag, validators.LastModified
		want[feed.URL] = validators
	}

	// The first spec feed is not due. Fetch positions therefore differ from
	// status positions, including when the window is replenished.
	active := feeds[1:]
	f := newGatedFetcher(active)
	for _, gate := range f.gates {
		close(gate)
	}
	for range fetchInOrder(t.Context(), f, fg, active) {
	}
	if got := len(f.cache); got != len(active) {
		t.Fatalf("fetched %d distinct feeds, want %d", got, len(active))
	}
	for _, feed := range active {
		if got, ok := f.cache[feed.URL]; !ok || got != want[feed.URL] {
			t.Errorf("validators for %q = %+v (fetched: %v), want %+v", feed.URL, got, ok, want[feed.URL])
		}
	}
}

// Leaving the loop early, by break or by panic, cancels the fetches still
// running and waits for them, and starts no more.
func TestFetchInOrder_StoppingEarlyCancelsRunningFetches(t *testing.T) {
	for name, stop := range map[string]func(){
		"break": func() {},
		"panic": func() { panic(testBoom) },
	} {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				fg, feeds := fetchGroup(maxConcurrentFetches * 2)
				f := newGatedFetcher(feeds)
				close(f.gates[feeds[0].URL])

				func() {
					defer func() { _ = recover() }()
					for range fetchInOrder(t.Context(), f, fg, feeds) {
						synctest.Wait()
						stop()
						break
					}
				}()

				if started, inFlight := f.counts(); started != maxConcurrentFetches || inFlight != 0 {
					t.Fatalf("%d started, %d still running, want %d and 0", started, inFlight, maxConcurrentFetches)
				}
			})
		})
	}
}

func TestFetchInOrder_NoFeeds(t *testing.T) {
	for feed := range fetchInOrder(t.Context(), &fakeFetcher{}, &v1beta1.FeedGroup{}, nil) {
		t.Fatalf("yielded %q, want nothing", feed.URL)
	}
}

// cannedFetcher answers every fetch of a URL with the same outcome, whatever
// validators it is sent.
type cannedFetcher map[string]fetchOutcome

func (f cannedFetcher) FetchEntries(_ context.Context, url string, _ rss.CacheValidators) (rss.FetchResult, error) {
	out := f[url]
	out.result.Entries = append([]rss.Entry(nil), out.result.Entries...)
	return out.result, out.err
}

// killedFetcher is a cannedFetcher whose fetch of killAt stands for the pod being
// killed: it calls onKill once the feeds ahead of it have been handled.
type killedFetcher struct {
	cannedFetcher
	killAt string
	onKill func()
}

func (f killedFetcher) FetchEntries(ctx context.Context, url string, v rss.CacheValidators) (rss.FetchResult, error) {
	if url == f.killAt {
		f.onKill()
	}
	return f.cannedFetcher.FetchEntries(ctx, url, v)
}
