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
	"time"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/maverickd650-labs/rss2discord/api/v1beta1"
	"github.com/maverickd650-labs/rss2discord/internal/rss"
)

// A feed that answers with Retry-After is not fetched again before the wait it
// asked for, across the passes its group makes meanwhile, and is retried
// promptly afterwards rather than at the group's next poll.
func TestReconcilePass_FeedRetryAfterIsHonoured(t *testing.T) {
	for _, status := range []int{http.StatusTooManyRequests, http.StatusServiceUnavailable} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			fg := passGroup(t, "fg-retry-after")
			fg.Spec.Interval, fg.Spec.RetryInterval = "1h", "5m"
			fg.Spec.Feeds = fg.Spec.Feeds[:1]
			fg.Status.Feeds = fg.Status.Feeds[:1]
			cad := cadenceOf(&fg.Spec)
			fetcher := &fakeFetcher{err: &rss.HTTPStatusError{StatusCode: status, RetryAfter: 20 * time.Minute}}
			pass := func(now time.Time) requeueDecision {
				verdict, plan := reconcilePass(context.Background(), fg, fetcher, &fakeSender{}, nil, cad, now, false)
				return plan.requeue(cad, verdict.retry, verdict.retryAfter)
			}

			// The deadline is read from the wall clock, so the passes are too.
			start := time.Now()
			pass(start)
			fs := &fg.Status.Feeds[0]
			if fs.BackoffUntil == nil || fs.BackoffUntil.Time.Before(start.Add(20*time.Minute)) {
				t.Fatalf("BackoffUntil = %v, want at least 20m after %v", fs.BackoffUntil, start)
			}
			if fs.RetryCount != 1 {
				t.Fatalf("RetryCount = %d, want 1: the failure still counts", fs.RetryCount)
			}

			next := pass(start.Add(5 * time.Minute))
			if fetcher.fetchCalls != 1 {
				t.Fatalf("fetched %d times, want 1: the wait is not over", fetcher.fetchCalls)
			}
			if wait := next.wait(); wait < 15*time.Minute || wait > 16*time.Minute {
				t.Fatalf("next reconcile in %v, want when the wait ends (about 15m), not the 1h poll", wait)
			}

			pass(start.Add(5*time.Minute + next.wait()))
			if fetcher.fetchCalls != 2 {
				t.Fatalf("fetched %d times, want 2 once the wait is over", fetcher.fetchCalls)
			}
		})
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
