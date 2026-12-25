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
	"errors"
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/maverickd650-labs/rss2discord/api/v1beta1"
	"github.com/maverickd650-labs/rss2discord/internal/rss"
)

const testDay = 24 * time.Hour

// Titles of the entries below.
const (
	futureFirst  = "first published"
	futureTypo   = "typo in its date"
	futureLater  = "published later"
	futureSecond = "second published"
)

// futureFeed drives one feed as entries are published to it.
type futureFeed struct {
	t       *testing.T
	fg      *v1beta1.FeedGroup
	feed    v1beta1.FeedSpec
	sender  *titleSender
	now     time.Time
	entries []rss.Entry
}

func newFutureFeed(t *testing.T, name string, catchUp int32) *futureFeed {
	t.Helper()
	fg, feed := newMetricsFeedGroup("future-entries", name, tmplTitle)
	fg.Spec.CatchUpLimit = &catchUp
	return &futureFeed{t: t, fg: fg, feed: feed, sender: &titleSender{}, now: testReconcileInstant}
}

// publish adds an entry titled title, dated ahead days after the feed's clock.
func (f *futureFeed) publish(title string, ahead int) {
	f.entries = append(f.entries, rss.Entry{ID: title, Title: title, Published: f.now.Add(time.Duration(ahead) * testDay)})
}

// withdraw removes the oldest entry of the feed.
func (f *futureFeed) withdraw() { f.entries = f.entries[1:] }

// fetch processes the feed, then moves the clock on by step.
func (f *futureFeed) fetch(step time.Duration) {
	f.t.Helper()
	run := testRun(f.t, f.fg, f.feed, rss.FetchResult{Entries: slices.Clone(f.entries)}, nil, f.sender)
	processFeed(f.t.Context(), run.withNow(f.now))
	f.now = f.now.Add(step)
}

func (f *futureFeed) assertDelivered(want ...string) {
	f.t.Helper()
	if !slices.Equal(f.sender.delivered, want) {
		f.t.Fatalf("delivered = %v, want %v", f.sender.delivered, want)
	}
}

func (f *futureFeed) status() *v1beta1.FeedStatus { return feedStatusFor(f.fg, f.feed.Name) }

// publishMany publishes and fetches count entries, one every step, and returns
// their titles.
func (f *futureFeed) publishMany(count int, step time.Duration) []string {
	f.t.Helper()
	titles := make([]string, count)
	for i := range titles {
		titles[i] = fmt.Sprintf("later%d", i)
		f.publish(titles[i], 0)
		f.fetch(step)
	}
	return titles
}

func TestFutureEntry_DoesNotHideLaterOnes(t *testing.T) {
	f := newFutureFeed(t, "typo", 5)
	f.publish(futureFirst, 0)
	f.fetch(testDay)
	f.publish(futureTypo, 365)
	f.fetch(testDay)

	// Enough entries to prune LastSent several times over: the typo stays in the
	// feed and must not be posted again.
	later := f.publishMany(2*maxLastSentPerFeed, testDay)
	f.assertDelivered(append([]string{futureFirst, futureTypo}, later...)...)
	if got := len(f.status().LastSent); got > maxLastSentPerFeed {
		t.Fatalf("LastSent has %d keys, want at most %d", got, maxLastSentPerFeed)
	}
}

// Once its date arrives the entry is an ordinary one, already sent, though
// four entries an hour have filled LastSent by then.
func TestFutureEntry_NotResentWhenItsDateArrives(t *testing.T) {
	f := newFutureFeed(t, "arrives", 5)
	f.publish(futureFirst, 0)
	f.publish(futureTypo, 4)
	f.fetch(testDay)
	later := f.publishMany(8*24*4, 15*time.Minute)
	f.assertDelivered(append([]string{futureFirst, futureTypo}, later...)...)
}

func TestFutureEntry_FirstSyncKeepsTheCatchUpLimit(t *testing.T) {
	for limit, want := range map[int32][]string{
		0: {futureLater},
		1: {"future2", futureLater},
		3: {futureSecond, "future1", "future2", futureLater},
	} {
		t.Run(fmt.Sprintf("limit %d", limit), func(t *testing.T) {
			f := newFutureFeed(t, fmt.Sprintf("first-%d", limit), limit)
			f.publish(futureFirst, -1)
			f.publish(futureSecond, 0)
			f.publish("future1", 30)
			f.publish("future2", 60)
			f.fetch(testDay)
			f.fetch(testDay)
			f.publish(futureLater, 0)
			f.fetch(testDay)
			f.assertDelivered(want...)
		})
	}
}

// A watermark that is already on a future-dated entry is freed without posting
// anything twice.
func TestFutureEntry_FreesAWatermarkAlreadyOnOne(t *testing.T) {
	f := newFutureFeed(t, "stuck", 5)
	f.status().Initialized = true
	f.status().LastSeenEntry = futureTypo
	f.publish(futureFirst, -1)
	f.publish(futureTypo, 365)
	f.fetch(testDay)
	f.assertDelivered()
	f.publish(futureLater, 0)
	f.fetch(testDay)
	f.assertDelivered(futureLater)
}

// A sent future-dated entry doesn't use up the catch-up limit once the
// watermark has scrolled out of the feed.
func TestFutureEntry_LeavesRoomForCatchUp(t *testing.T) {
	f := newFutureFeed(t, "scrolled", 1)
	f.publish(futureFirst, 0)
	f.publish(futureTypo, 365)
	f.fetch(testDay)
	f.withdraw()
	f.publish(futureLater, 0)
	f.fetch(testDay)
	f.assertDelivered(futureTypo, futureLater)
}

// A feed that dates its entries ahead on purpose, or only by hours, keeps being
// read by date.
func TestFutureEntry_OrdinaryFeedsAreUnchanged(t *testing.T) {
	calendar := make([]rss.Entry, maxFutureDated+2) // the first is dated now, the rest days ahead
	for i := range calendar {
		calendar[i] = rss.Entry{ID: fmt.Sprint(i), Published: testReconcileInstant.Add(time.Duration(2*i) * testDay)}
	}
	for name, entries := range map[string][]rss.Entry{
		"calendar":            calendar,
		"every entry is":      calendar[1:4],
		"a day ahead at most": {calendar[0], {ID: "zone", Published: testReconcileInstant.Add(testDay)}},
	} {
		t.Run(name, func(t *testing.T) {
			ledger := newDeliveryLedger(&v1beta1.FeedStatus{}, entries)
			ledger.setFutureAside(ts(testReconcileTime))
			if ledger.futureFrom != len(entries) {
				t.Fatalf("futureFrom = %d, want nothing set aside of %d", ledger.futureFrom, len(entries))
			}
		})
	}
}

// A feed that dates every entry a little over a day ahead never delivers an
// ordinary one, so the watermark has to follow the set-aside entries before
// LastSent is too small to remember them all.
func TestFutureEntry_EveryNewEntryDatedAhead(t *testing.T) {
	for name, step := range map[string]time.Duration{
		"daily":       testDay,
		"half-hourly": 30 * time.Minute,
	} {
		t.Run(name, func(t *testing.T) {
			f := newFutureFeed(t, "ahead-"+name, 5)
			f.publish(futureFirst, 0)
			f.fetch(step)
			want := make([]string, 0, 1+3*maxLastSentPerFeed)
			want = append(want, futureFirst)
			for i := range 3 * maxLastSentPerFeed {
				title := fmt.Sprintf("ahead%d", i)
				// Identified by a link with a fragment, which takes two LastSent keys.
				f.entries = append(f.entries, rss.Entry{
					ID: "https://example.com/" + title + "#top", IDSource: rss.IDFromLink,
					Title: title, Published: f.now.Add(25 * time.Hour),
				})
				f.fetch(step)
				want = append(want, title)
			}
			f.assertDelivered(want...)
		})
	}
}

// An ordinary entry that shares its ID with a future-dated one is still handled
// at its own place: the entry behind it, whose send fails, is retried.
func TestFutureEntry_SharingAnIDKeepsTheNextEntry(t *testing.T) {
	f := newFutureFeed(t, "shared", 5)
	f.publish(futureFirst, -3)
	f.fetch(testDay)
	f.publish(futureTypo, -2)
	f.publish(futureTypo, 365)
	f.publish(futureSecond, -1)
	f.sender.errs = map[string]error{futureSecond: errors.New("connection reset")}
	f.fetch(testDay)
	f.assertDelivered(futureFirst, futureTypo)
	f.sender.errs = nil
	f.fetch(testDay)
	f.assertDelivered(futureFirst, futureTypo, futureSecond)
}
