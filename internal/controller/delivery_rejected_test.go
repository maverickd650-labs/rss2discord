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
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/prometheus/client_golang/prometheus/testutil"
	apimeta "k8s.io/apimachinery/pkg/api/meta"
	"k8s.io/client-go/tools/events"

	"github.com/maverickd650-labs/rss2discord/api/v1beta1"
	"github.com/maverickd650-labs/rss2discord/internal/discord"
	"github.com/maverickd650-labs/rss2discord/internal/rss"
)

// Titles of the entries the tests below feed, by what becomes of them.
const (
	titleBad   = "rejected entry"
	titleGood  = "accepted entry"
	titleNewer = "newest entry"
	titleNext  = "second entry"
)

var (
	errRejected    = &discord.HTTPStatusError{StatusCode: 400, Status: "400 rejected"}
	errUnavailable = &discord.HTTPStatusError{StatusCode: 503, Status: "503 down"}
)

// titleSender is a MessageSender that fails the messages whose content is a key
// of errs, and records the content of every attempt and every delivery.
type titleSender struct {
	errs                 map[string]error
	attempted, delivered []string
}

func (s *titleSender) SendMessage(_ context.Context, msg discord.Message) error {
	s.attempted = append(s.attempted, msg.Content)
	if err := s.errs[msg.Content]; err != nil {
		return err
	}
	s.delivered = append(s.delivered, msg.Content)
	return nil
}

// rejectedFeed drives one feed whose sender rejects some of its entries, one
// reconcile per backoff.
type rejectedFeed struct {
	t        *testing.T
	fg       *v1beta1.FeedGroup
	feed     v1beta1.FeedSpec
	sender   *titleSender
	recorder *events.FakeRecorder
	now      time.Time
}

func newRejectedFeed(t *testing.T, name, template string, errs map[string]error) *rejectedFeed {
	t.Helper()
	fg, feed := newMetricsFeedGroup("delivery-rejected", name, template)
	return &rejectedFeed{
		t: t, fg: fg, feed: feed, sender: &titleSender{errs: errs},
		recorder: events.NewFakeRecorder(20), now: testReconcileInstant,
	}
}

// reconcile processes one fetch of entries titled titles, oldest first, after
// any backoff has passed.
func (f *rejectedFeed) reconcile(titles ...string) attemptVerdict {
	f.t.Helper()
	entries := make([]rss.Entry, len(titles))
	for i, title := range titles {
		entries[i] = rss.Entry{ID: title, Title: title, Seq: len(titles) - i}
	}
	f.now = f.now.Add(maxPermanentBackoff)
	run := testRun(f.t, f.fg, f.feed, rss.FetchResult{Entries: entries, ETag: "v1"}, nil, f.sender)
	return processFeed(f.t.Context(), run.withRecorder(f.recorder).withNow(f.now))
}

func (f *rejectedFeed) status() *v1beta1.FeedStatus { return feedStatusFor(f.fg, f.feed.Name) }

func (f *rejectedFeed) assertDelivered(want ...string) {
	f.t.Helper()
	if !slices.Equal(f.sender.delivered, want) {
		f.t.Fatalf("delivered = %v, want %v", f.sender.delivered, want)
	}
}

// assertHeld fails unless nothing was skipped: the feed still reports the
// rejection, has no watermark and stored no validators.
func (f *rejectedFeed) assertHeld() {
	f.t.Helper()
	assertNoSkipEvent(f.t, f.recorder)
	fs := f.status()
	if fs.LastSeenEntry != "" || len(fs.LastSent) != 0 {
		f.t.Fatalf("status = %+v, want every entry held", fs)
	}
	f.assertETag("")
	if fs.LastError == "" || fs.BackoffUntil == nil {
		f.t.Fatalf("LastError = %q, BackoffUntil = %v, want the feed failing and backed off", fs.LastError, fs.BackoffUntil)
	}
}

// assertETag fails unless the stored validator is want: "" while an entry of
// the fetch is still held.
func (f *rejectedFeed) assertETag(want string) {
	f.t.Helper()
	if got := f.status().ETag; got != want {
		f.t.Fatalf("ETag = %q, want %q", got, want)
	}
}

// assertSettled fails unless the watermark is at lastSeen, the fetch is
// accounted for and no failure is left.
func (f *rejectedFeed) assertSettled(lastSeen string) {
	f.t.Helper()
	fs := f.status()
	if fs.Rejection != nil {
		f.t.Fatalf("Rejection = %+v, want it cleared", fs.Rejection)
	}
	if fs.LastSeenEntry != lastSeen || fs.LastError != "" {
		f.t.Fatalf("LastSeenEntry = %q, LastError = %q, want %q and no error", fs.LastSeenEntry, fs.LastError, lastSeen)
	}
	if fs.BackoffUntil != nil {
		f.t.Fatalf("BackoffUntil = %v, want none", fs.BackoffUntil)
	}
	assertRetryCount(f.t, fs, 0)
	f.assertETag("v1")
}

func (f *rejectedFeed) outcomes(label string) float64 {
	return testutil.ToFloat64(feedOperationsTotal.WithLabelValues(f.fg.Namespace, f.fg.Name, f.feed.Name, label))
}

func TestRejectedEntry_SkippedOnceALaterOneIsDelivered(t *testing.T) {
	f := newRejectedFeed(t, "skipped", tmplTitle, map[string]error{titleBad: errRejected})

	for range maxRejectedAttempts - 1 {
		f.reconcile(titleBad, titleGood, titleNewer)
		f.assertDelivered()
		f.assertHeld()
	}

	assertQuiet(t, f.reconcile(titleBad, titleGood, titleNewer))
	f.assertDelivered(titleGood, titleNewer)
	assertEventReason(t, f.recorder, reasonEntrySkipped)
	f.assertSettled(titleNewer)
	if got := f.outcomes(outcomeSkipped); got != 1 {
		t.Fatalf("skipped outcomes = %v, want 1", got)
	}

	// Neither the skipped entry nor the delivered ones are posted again.
	attempts := len(f.sender.attempted)
	f.reconcile(titleBad, titleGood, titleNewer)
	if got := len(f.sender.attempted); got != attempts {
		t.Fatalf("send attempts = %d after another reconcile, want still %d", got, attempts)
	}
}

// An entry's rejections are its own: neither another entry's nor other failures
// of the feed bring it closer to being skipped.
func TestRejectedEntry_OnlyItsOwnRejectionsCount(t *testing.T) {
	const gone = "withdrawn entry"
	for name, before := range map[string]func(f *rejectedFeed){
		"another entry's rejections": func(f *rejectedFeed) {
			f.sender.errs[gone] = errRejected
			for range maxRejectedAttempts - 1 {
				f.reconcile(gone, titleBad, titleGood)
			}
		},
		"server errors": func(f *rejectedFeed) {
			f.sender.errs[titleBad] = errUnavailable
			for range maxRejectedAttempts - 1 {
				f.reconcile(titleBad, titleGood)
			}
			f.sender.errs[titleBad] = errRejected
		},
	} {
		t.Run(name, func(t *testing.T) {
			f := newRejectedFeed(t, "own-count", tmplTitle, map[string]error{titleBad: errRejected})
			before(f)
			for range maxRejectedAttempts - 1 {
				f.reconcile(titleBad, titleGood)
				f.assertDelivered()
				f.assertHeld()
			}
			f.reconcile(titleBad, titleGood)
			f.assertDelivered(titleGood)
			f.assertSettled(titleGood)
		})
	}
}

// A rejected link stays the same entry while its ref rotates and while links
// that differ only by fragment come and go, but those links are not it.
func TestRejectionCount_FollowsTheEntryAcrossFetches(t *testing.T) {
	const (
		v1 = "https://example.com/post#v1"
		v2 = "https://example.com/post#v2"
	)
	cases := map[string]struct {
		// fetches are the links of each fetch; the first one is rejected.
		fetches [][]string
		want    int32
	}{
		"rotating ref":             {fetches: [][]string{{"https://example.com/a?ref=1"}, {"https://example.com/a?ref=2"}}, want: 2},
		"sibling comes and goes":   {fetches: [][]string{{v1}, {v1, v2}, {v1}}, want: 3},
		"sibling is another entry": {fetches: [][]string{{v1, v2}, {v2, v1}}, want: 1},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			fs := &v1beta1.FeedStatus{}
			var got int32
			for _, links := range tc.fetches {
				entries := make([]rss.Entry, len(links))
				for i, link := range links {
					entries[i] = rss.Entry{ID: link, IDSource: rss.IDFromLink}
				}
				got = retryStateOf(fs).rejected(newDeliveryLedger(fs, entries).keys(entries[0]))
			}
			if got != tc.want {
				t.Fatalf("rejections = %d, want %d", got, tc.want)
			}
		})
	}
}

func TestRejectedEntry_HeldUntilALaterEntryAppears(t *testing.T) {
	f := newRejectedFeed(t, "alone", tmplTitle, map[string]error{titleBad: errRejected})

	for range maxRejectedAttempts + 2 {
		f.reconcile(titleBad)
	}
	f.assertHeld()

	f.reconcile(titleBad, titleGood)
	f.assertDelivered(titleGood)
}

func TestRejectedEntry_SeveralInARowAreSkippedTogether(t *testing.T) {
	// "unrenderable" fails to render: it would otherwise wait forever behind
	// the rejected entry without retries of its own.
	template := `{{if eq .Title "unrenderable"}}{{.Title.Nope}}{{else}}{{.Title}}{{end}}`
	f := newRejectedFeed(t, "several", template, map[string]error{"bad1": errRejected, "bad2": errRejected})

	for range maxRejectedAttempts {
		f.reconcile("bad1", "unrenderable", "bad2", titleGood)
	}
	f.assertDelivered(titleGood)
	if got := f.outcomes(outcomeSkipped); got != 3 {
		t.Fatalf("skipped outcomes = %v, want 3", got)
	}
	for _, want := range []string{eventReasonSendFailed, eventReasonRenderFailed, eventReasonSendFailed} {
		ev, _ := nextEvent(f.recorder)
		if !strings.Contains(ev, reasonEntrySkipped) || !strings.Contains(ev, want) {
			t.Fatalf("event = %q, want %s for %s", ev, reasonEntrySkipped, want)
		}
	}
}

// A configuration Discord rejects fails every message, so nothing is skipped
// and each reconcile stops after a bounded number of sends.
func TestRejectedEntry_HeldWhenEveryEntryIsRejected(t *testing.T) {
	titles := []string{"a", "b", "c", "d", "e", "f", "g", "h"}
	errs := map[string]error{}
	for _, title := range titles {
		errs[title] = errRejected
	}
	f := newRejectedFeed(t, "all", tmplTitle, errs)
	f.fg.Spec.CatchUpLimit = new(int32(len(titles)))

	for range maxRejectedAttempts {
		f.sender.attempted = nil
		f.reconcile(titles...)
	}
	f.assertHeld()
	if got, want := len(f.sender.attempted), 1+maxRejectedProbes; got != want {
		t.Fatalf("sends in the probing reconcile = %d, want %d", got, want)
	}
	assertRetryCount(t, f.status(), maxRejectedAttempts)
}

// A run of rejected entries longer than the first probing reconcile covers
// doesn't block the feed for good: each later one probes further.
func TestRejectedEntry_LongRunIsEventuallyPassed(t *testing.T) {
	const run = 2*maxRejectedProbes + 1 // the first is held, the rest are probes
	errs := map[string]error{}
	titles := make([]string, 0, run+1)
	for i := range run {
		title := fmt.Sprintf("bad%d", i)
		titles, errs[title] = append(titles, title), errRejected
	}
	titles = append(titles, titleGood)
	f := newRejectedFeed(t, "long-run", tmplTitle, errs)
	f.fg.Spec.CatchUpLimit = new(int32(len(titles)))

	for range maxRejectedAttempts + 1 {
		f.reconcile(titles...)
		f.assertDelivered()
		f.assertHeld()
	}
	f.reconcile(titles...)
	f.assertDelivered(titleGood)
	f.assertSettled(titleGood)
}

func TestRejectedProbes_GrowsToTheCap(t *testing.T) {
	for rejections, want := range map[int32]int{
		maxRejectedAttempts:     maxRejectedProbes,
		maxRejectedAttempts + 1: 2 * maxRejectedProbes,
		maxRejectedAttempts + 9: maxRejectedProbesCap,
		math.MaxInt32:           maxRejectedProbesCap,
	} {
		if got := rejectedProbes(rejections); got != want {
			t.Errorf("rejectedProbes(%d) = %d, want %d", rejections, got, want)
		}
	}
}

// A probe that fails for a reason unrelated to its content proves nothing.
func TestRejectedEntry_HeldWhenTheProbeFailsOtherwise(t *testing.T) {
	f := newRejectedFeed(t, "probe-503", tmplTitle, map[string]error{titleBad: errRejected, titleNext: errUnavailable})
	for range maxRejectedAttempts {
		f.reconcile(titleBad, titleNext, "last")
	}
	f.assertDelivered()
	f.assertHeld()
	if got := f.status().LastError; got != errRejected.Error() {
		t.Fatalf("LastError = %q, want the rejected entry's", got)
	}
	if got := f.outcomes(sendErrorOutcome(classServerError)); got != 1 {
		t.Fatalf("server_error outcomes = %v, want the probe counted once", got)
	}
}

func TestRejectedEntry_ProbeRateLimitReachesTheVerdict(t *testing.T) {
	f := newRejectedFeed(t, "probe-429", tmplTitle, map[string]error{
		titleBad: errRejected, titleNext: &discord.RateLimitError{RetryAfter: 7 * time.Second},
	})
	var verdict attemptVerdict
	for range maxRejectedAttempts {
		verdict = f.reconcile(titleBad, titleNext)
	}
	if verdict.retryAfter != 7*time.Second || !verdict.pending {
		t.Fatalf("verdict = %+v, want pending with a 7s wait", verdict)
	}
	f.assertHeld()
	// The status still explains the entry holding the feed, not the probe.
	if got := f.status().LastError; got != errRejected.Error() {
		t.Fatalf("LastError = %q, want the rejected entry's", got)
	}
	if c := apimeta.FindStatusCondition(f.status().Conditions, v1beta1.FeedConditionTypeDelivered); c == nil || c.Reason != reasonClientError {
		t.Fatalf("Delivered = %+v, want reason %s", c, reasonClientError)
	}
	if got := f.outcomes(outcomeRateLimited); got != 1 {
		t.Fatalf("rate_limited outcomes = %v, want the probe counted once", got)
	}
}

// Only a 400 blames the entry: any other failure never tries later entries.
func TestRejectedEntry_OtherFailuresNeverProbe(t *testing.T) {
	for name, err := range map[string]error{
		"webhook-gone": &discord.HTTPStatusError{StatusCode: 404, Status: "404 gone"},
		"forbidden":    &discord.HTTPStatusError{StatusCode: 403, Status: "403 denied"},
		"unavailable":  errUnavailable,
		"network":      errors.New(testBoom),
	} {
		t.Run(name, func(t *testing.T) {
			f := newRejectedFeed(t, "other-"+name, tmplTitle, map[string]error{titleBad: err})
			for range maxRejectedAttempts + 2 {
				f.reconcile(titleBad, titleNext)
			}
			f.assertDelivered()
			if slices.Contains(f.sender.attempted, titleNext) {
				t.Fatalf("attempted = %v, want only the first entry", f.sender.attempted)
			}
		})
	}
}

func TestRejectedEntry_FilteredEntriesAreNotProbes(t *testing.T) {
	f := newRejectedFeed(t, "filtered", tmplTitle, map[string]error{titleBad: errRejected})
	f.feed.Filter = &v1beta1.Filter{Exclude: &v1beta1.FilterRules{Keywords: []string{"noise"}}}
	for range maxRejectedAttempts {
		f.reconcile(titleBad, "noise")
	}
	f.assertDelivered()
	f.assertHeld()
}
