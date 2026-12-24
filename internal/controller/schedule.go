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
	"time"

	"github.com/maverickd650-labs/rss2discord/api/v1beta1"
	"k8s.io/apimachinery/pkg/util/wait"
)

// requeueJitterMaxFactor bounds the jitter added to a periodic (interval or
// retry-interval driven) requeue: up to 10% longer than the base duration,
// per wait.Jitter's contract. Without this, FeedGroups created together with
// the same interval requeue in lockstep forever -- every one of their
// fetches (and, for FeedGroups sharing a webhook, every Discord send) lands
// in the same instant, indefinitely.
const requeueJitterMaxFactor = 0.1

// jitterDuration adds up to requeueJitterMaxFactor extra to duration when
// enabled is true, and returns duration unchanged otherwise. Split out from
// groupSync settlement so it can be unit-tested without a real client.Client
// (its applyStatus call needs one).
func jitterDuration(duration time.Duration, enabled bool) time.Duration {
	if !enabled {
		return duration
	}
	return wait.Jitter(duration, requeueJitterMaxFactor)
}

// feedPlan is the outcome of deciding which feeds a reconcile fetches.
type feedPlan struct {
	// active are the feeds to fetch, in spec order.
	active []v1beta1.FeedSpec
	// nextDue is how long until the soonest feed skipped as not-yet-due, or as
	// waiting out its server's Retry-After, becomes due; zero when no feed was
	// skipped for those reasons.
	nextDue time.Duration
}

// boundNextDue lowers nextDue to until if that is sooner.
func (p *feedPlan) boundNextDue(until time.Duration) {
	if p.nextDue == 0 || until < p.nextDue {
		p.nextDue = until
	}
}

// advance accounts for the time a pass took: nextDue was measured when the plan
// was made, and the requeue is counted from when the pass ends.
func (p *feedPlan) advance(elapsed time.Duration) {
	if p.nextDue > 0 {
		p.nextDue = max(p.nextDue-elapsed, 1) // zero would mean no wake time
	}
}

// wakeForWaits bounds nextDue by the waits that the servers of the feeds just
// fetched asked for (Retry-After), as of now. The plan was made before those
// fetches, so it doesn't know of them. A wait still running when the pass began
// is one it recorded, since a feed in backoff isn't fetched; one that has ended
// since makes its feed due at once.
func (p *feedPlan) wakeForWaits(feedGroup *v1beta1.FeedGroup, began, now time.Time) {
	for _, feed := range p.active {
		fs := feedStatusFor(feedGroup, feed.Name)
		if retryStateOf(fs).active(began) && runOf(fs).serverRequested() {
			p.boundNextDue(max(fs.BackoffUntil.Sub(now), 1)) // zero would mean no wake time
		}
	}
}

// planFeeds decides, as of now, which of the group's feeds to fetch. Suspended
// feeds are skipped. A feed in permanent-failure
// backoff is skipped next, before the due check: backoff outranks the "failing
// feeds are always due" rule, and a backed-off feed contributes no wake time.
// A feed waiting out its server's Retry-After is skipped the same way, but
// bounds nextDue: its failure is transient, so it is retried once the wait ends.
// A feed that is not yet due is skipped and bounds nextDue, so the requeue
// cannot sleep past the moment it becomes due (e.g. after a restart
// mid-interval). force (a spec change) makes every non-backed-off feed due. The
// poll interval is cad.poll; an unparsable Interval is reported by
// groupSync settlement (cad.err).
func planFeeds(feedGroup *v1beta1.FeedGroup, cad cadence, now time.Time, force bool) feedPlan {
	pollInterval := cad.poll
	plan := feedPlan{active: make([]v1beta1.FeedSpec, 0, len(feedGroup.Spec.Feeds))}
	for _, feed := range feedGroup.Spec.Feeds {
		if feed.Suspend {
			continue
		}
		fs := feedStatusFor(feedGroup, feed.Name)
		if fs != nil && retryStateOf(fs).active(now) {
			if runOf(fs).serverRequested() {
				plan.boundNextDue(fs.BackoffUntil.Sub(now))
			}
			continue
		}
		if fs != nil && !feedDue(fs, pollInterval, now, force) {
			if until, ok := checkOf(fs).untilDue(pollInterval, now); ok {
				plan.boundNextDue(until)
			}
			continue
		}
		plan.active = append(plan.active, feed)
	}
	return plan
}

// requeueDecision is how long to wait before the next reconcile, as the inputs
// wait turns into a duration: the base delay (already resolved by the cadence,
// or an externally dictated Retry-After), whether to jitter it, and the bound a
// not-yet-due feed puts on it.
type requeueDecision struct {
	delay time.Duration
	// jitter is false only for an externally dictated wait (Discord's
	// Retry-After), which is already the exact minimum Discord demands.
	jitter  bool
	nextDue time.Duration
}

// retryRequeue is the decision after a reconcile that could not attempt any
// feed (e.g. the webhook secret is unusable): wait the cadence's retry
// interval.
func retryRequeue(cad cadence) requeueDecision {
	return requeueDecision{delay: cad.retry, jitter: true}
}

// requeue decides the wait after feeds were processed. A Discord rate limit
// overrides everything: the exact Retry-After, unjittered, regardless of
// sibling feeds. Otherwise the wait is the retry interval if any feed wants a
// retry and the poll interval if not, jittered, and shortened to the plan's
// nextDue by bound.
func (p feedPlan) requeue(cad cadence, wantRetry bool, rateLimitRetryAfter time.Duration) requeueDecision {
	if rateLimitRetryAfter > 0 {
		return requeueDecision{delay: rateLimitRetryAfter}
	}
	if wantRetry {
		d := retryRequeue(cad)
		d.nextDue = p.nextDue
		return d
	}
	return requeueDecision{delay: cad.poll, jitter: true, nextDue: p.nextDue}
}

// wait is the final wait before the next reconcile: delay jittered when
// d.jitter is set, then bounded by d.nextDue.
func (d requeueDecision) wait() time.Duration {
	return d.bound(jitterDuration(d.delay, d.jitter))
}

// bound shortens delay to the soonest not-yet-due feed, never below
// minParsedInterval. A delay already shorter than nextDue is left alone.
func (d requeueDecision) bound(delay time.Duration) time.Duration {
	if d.nextDue > 0 && d.nextDue < delay {
		return max(d.nextDue, minParsedInterval)
	}
	return delay
}

// feedDue reports whether fs should be fetched this reconcile. A feed is due
// when its spec just changed (force), it has never been checked (or LastChecked does not parse), it has an
// outstanding failure (those follow the RetryInterval cadence the group's
// requeue already encodes), or a full interval has elapsed since its last
// successful check. An unparsable LastChecked counts as due.
func feedDue(fs *v1beta1.FeedStatus, interval time.Duration, now time.Time, force bool) bool {
	check := checkOf(fs)
	if force || check.failedOrRetrying() {
		return true
	}
	until, ok := check.untilDue(interval, now)
	return !ok || until <= 0
}
