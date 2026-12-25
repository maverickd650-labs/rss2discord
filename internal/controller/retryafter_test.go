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
	"net/http"
	"testing"
	"testing/synctest"
	"time"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/maverickd650-labs/rss2discord/api/v1beta1"
	"github.com/maverickd650-labs/rss2discord/internal/discord"
	"github.com/maverickd650-labs/rss2discord/internal/rss"
)

// A feed that answers with Retry-After is not fetched again before the wait it
// asked for, across the passes its group makes meanwhile, and is retried
// promptly afterwards rather than at the group's next poll.
func TestReconcilePass_FeedRetryAfterIsHonoured(t *testing.T) {
	for _, status := range []int{http.StatusTooManyRequests, http.StatusServiceUnavailable} {
		t.Run(http.StatusText(status), func(t *testing.T) { checkRetryAfterHonoured(t, status) })
	}
}

func checkRetryAfterHonoured(t *testing.T, status int) {
	t.Helper()
	synctest.Test(t, func(t *testing.T) {
		g := newWaitingGroup(t, status, 20*time.Minute)

		assertWait(t, g.pass(1), 20*time.Minute)
		if got := g.fg.Status.Feeds[0].RetryCount; got != 1 {
			t.Fatalf("RetryCount = %d, want 1: the failure still counts", got)
		}

		time.Sleep(5 * time.Minute)
		assertWait(t, g.pass(1), 15*time.Minute) // the wait is not over

		time.Sleep(15*time.Minute + time.Second)
		g.pass(2)
	})
}

// waitingGroup is a one-feed group (poll 1h, retry 5m) whose feed always
// answers with a Retry-After. Use it in a synctest bubble.
type waitingGroup struct {
	t       *testing.T
	fg      *v1beta1.FeedGroup
	fetcher *fakeFetcher
}

func newWaitingGroup(t *testing.T, status int, retryAfter time.Duration) waitingGroup {
	t.Helper()
	fg := passGroup(t, "fg-retry-after")
	fg.Spec.Interval, fg.Spec.RetryInterval, fg.Spec.Retries = "1h", "5m", new(int32(3))
	fg.Spec.Feeds, fg.Status.Feeds = fg.Spec.Feeds[:1], fg.Status.Feeds[:1]
	return waitingGroup{t, fg, &fakeFetcher{err: &rss.HTTPStatusError{StatusCode: status, RetryAfter: retryAfter}}}
}

// pass runs one reconcile pass now, checks how many fetches there have been in
// all, and returns the wait before the next pass.
func (g waitingGroup) pass(wantFetches int) time.Duration {
	g.t.Helper()
	p := testPass(g.fg, g.fetcher, &fakeSender{})
	p.now = time.Now()
	verdict, plan := reconcilePass(g.t.Context(), p)
	if g.fetcher.fetchCalls != wantFetches {
		g.t.Fatalf("fetched %d times, want %d", g.fetcher.fetchCalls, wantFetches)
	}
	return plan.requeue(p.cadence, verdict.retry, verdict.retryAfter).wait()
}

// assertWait allows for the second a stored deadline is rounded up by.
func assertWait(t *testing.T, got, want time.Duration) {
	t.Helper()
	if got < want || got > want+time.Second {
		t.Fatalf("next reconcile in %v, want %v", got, want)
	}
}

// The pass that records the wait schedules its end even with no retries left.
func TestReconcilePass_FeedRetryAfterWakesWithRetriesExhausted(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		g := newWaitingGroup(t, http.StatusServiceUnavailable, 20*time.Minute)
		g.fg.Spec.Retries = new(int32(1))
		assertWait(t, g.pass(1), 20*time.Minute)
	})
}

// A wait shorter than the retry interval doesn't speed the retry up.
func TestReconcilePass_ShortFeedRetryAfterKeepsRetryInterval(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		g := newWaitingGroup(t, http.StatusServiceUnavailable, 30*time.Second)
		assertWait(t, g.pass(1), 5*time.Minute)
	})
}

// The time a pass takes comes off the wake time it planned at its start.
func TestReconcilePass_WakeTimeAllowsForThePass(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		fg := passGroup(t, "fg-slow-pass")
		fg.Spec.Interval = "1h"
		checked := metav1.NewTime(time.Now().Add(-50 * time.Minute))
		feedStatusFor(fg, testFeedName(passFeedA)).LastChecked = &checked
		p := testPass(fg, feedAFirst(rss.FetchResult{NotModified: true}), &fakeSender{}) // feed-b takes a minute
		p.now = time.Now()
		if _, plan := reconcilePass(t.Context(), p); plan.nextDue != 9*time.Minute {
			t.Fatalf("nextDue = %v, want 9m: due in 10m, less the minute the pass took", plan.nextDue)
		}
	})
}

// A wait that ends while the pass is still busy with another feed makes its feed
// due at once, not at the next poll.
func TestReconcilePass_FeedRetryAfterEndingMidPassWakesAtOnce(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		fg := passGroup(t, "fg-wait-ends-mid-pass")
		fg.Spec.Interval, fg.Spec.RetryInterval = "1h", "10s"
		// feed-a is refused at once; feed-b takes a minute.
		fetcher := delayedFetcher{cannedFetcher{
			passFeedA: {err: &rss.HTTPStatusError{StatusCode: http.StatusServiceUnavailable, RetryAfter: 10 * time.Second}},
			passFeedB: {result: rss.FetchResult{NotModified: true}},
		}, map[string]time.Duration{passFeedB: time.Minute}}
		p := testPass(fg, fetcher, &fakeSender{})
		p.now = time.Now()

		verdict, plan := reconcilePass(t.Context(), p)

		if got := plan.requeue(p.cadence, verdict.retry, verdict.retryAfter).wait(); got != minParsedInterval {
			t.Fatalf("next reconcile in %v, want the %v floor", got, minParsedInterval)
		}
	})
}

// abandonedFetcher answers feed-a with an entry, and feed-b with a Retry-After
// only once the pass has been cut short, so that it is never yielded.
type abandonedFetcher struct{ waiting fakeFetcher }

func (f *abandonedFetcher) FetchEntries(ctx context.Context, url string, v rss.CacheValidators) (rss.FetchResult, error) {
	if url == passFeedB {
		<-ctx.Done() // the pass was cut short; the refusal raced with it
		return f.waiting.FetchEntries(ctx, url, v)
	}
	return oneEntryFetch(), nil
}

// A Discord rate limit ends the pass, but a wait another feed's server asked
// for is still recorded.
func TestReconcilePass_RateLimitKeepsAnotherFeedsRetryAfter(t *testing.T) {
	fg := passGroup(t, "fg-ratelimit-wait")
	fetcher := &abandonedFetcher{fakeFetcher{err: &rss.HTTPStatusError{StatusCode: 429, RetryAfter: time.Hour}}}
	sender := &fakeSender{results: []error{&discord.RateLimitError{RetryAfter: 7 * time.Second}}}

	verdict, _ := reconcilePass(t.Context(), testPass(fg, fetcher, sender))

	if verdict.retryAfter != 7*time.Second || len(sender.sent) != 1 {
		t.Fatalf("verdict = %+v with %d sends, want Discord's 7s and one send", verdict, len(sender.sent))
	}
	if b := feedStatusFor(fg, testFeedName(passFeedB)); !retryStateOf(b).active(time.Now().Add(59 * time.Minute)) {
		t.Fatalf("feed-b BackoffUntil = %v, want an hour from now", b.BackoffUntil)
	}
}

// Without the header a transient failure keeps its usual schedule.
func TestProcessFeed_TransientFailureWithoutRetryAfterSetsNoBackoff(t *testing.T) {
	fg, feed := newMetricsFeedGroup("retry-after-none", "fg-retry-after-none", "")
	fg.Spec.Retries = new(int32(3))
	verdict := processFeed(t.Context(), testRun(t, fg, feed, rss.FetchResult{}, &rss.HTTPStatusError{StatusCode: 503}, nil))
	if !verdict.retry {
		t.Error("want a retry")
	}
	if got := feedStatusFor(fg, feed.Name).BackoffUntil; got != nil {
		t.Errorf("BackoffUntil = %v, want none", got)
	}
}

// Stored times keep whole seconds, so the deadline must round up, never down.
func TestRetryStateDeferFor_RoundsUp(t *testing.T) {
	for _, tc := range []struct{ now, want time.Duration }{
		{now: 0, want: time.Minute},
		{now: time.Millisecond, want: time.Minute + time.Second},
	} {
		fs := &v1beta1.FeedStatus{}
		retryStateOf(fs).deferFor(time.Minute, scheduleNow.Add(tc.now))
		if want := scheduleNow.Add(tc.want); !fs.BackoffUntil.Time.Equal(want) {
			t.Errorf("deferFor at +%v = %v, want %v", tc.now, fs.BackoffUntil.Time, want)
		}
	}
}

// A permanent failure's backoff still wakes nobody: only a wait the feed's
// server asked for does.
func TestPlanFeeds_PermanentFetchBackoffAddsNoWakeTime(t *testing.T) {
	fg := scheduleGroup("1h", v1beta1.FeedStatus{
		Name: testFeedName(passFeedA), URL: passFeedA, RetryCount: 1, BackoffUntil: stamp(10 * time.Minute),
	})
	setFeedCondition(&fg.Status.Feeds[0], v1beta1.FeedConditionTypeReachable, metav1.ConditionFalse, reasonHTTP404, "gone", 1)
	plan := planFeeds(fg, cadenceOf(&fg.Spec), scheduleNow, false)
	if len(plan.active) != 0 || plan.nextDue != 0 {
		t.Fatalf("plan = %+v, want the feed skipped and no wake time", plan)
	}
}
