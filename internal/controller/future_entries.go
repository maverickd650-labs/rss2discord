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
	"slices"
	"time"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/maverickd650-labs/rss2discord/internal/rss"
)

// An entry dated in the future (usually a typo in its year or month) sorts
// after everything published until that date. As the watermark it would hide
// all of those entries until it left the feed, so such entries are set aside:
// they are delivered like any other but never become the watermark, and
// LastSent alone remembers them.

// futureDatedAfter is how far ahead of the reconcile an entry must be dated to
// be set aside. A smaller lead is more likely a time zone mistake, which a feed
// makes on every entry and which doesn't change their order.
const futureDatedAfter = 24 * time.Hour

// maxFutureDated is the most entries set aside in one fetch. A feed with more
// dates its entries ahead on purpose (an events calendar), and LastSent is too
// small to remember them all, so it is read by date alone.
const maxFutureDated = 10

// setFutureAside sets aside the entries dated more than futureDatedAfter past
// now, which are the last ones of the sorted fetch (see firstFuture), and with
// them the entries set aside earlier whose date has drawn near or passed: they
// stay aside until an entry dated after them is delivered, or until there are
// too many to remember (see keepSentAside).
//
// A watermark already on such an entry moves back to the newest entry that
// isn't. The entries up to it are recorded as sent, so none of them is
// delivered again.
func (l *deliveryLedger) setFutureAside(now metav1.Time) {
	first, ok := l.firstFuture(now.Add(futureDatedAfter))
	if !ok {
		return
	}
	l.futureFrom = first
	at := l.resume()
	if at.index >= first {
		for _, rec := range l.ids[first : at.index+1] {
			l.recordKeys(rec, now)
		}
		l.markNewest()
	}
	if at.state == watermarkFound {
		l.keepSentAside(at.index)
	}
}

// firstFuture is the index of the first entry dated after cutoff, or
// len(entries) when there is none. ok is false when none may be set aside:
// there are more than maxFutureDated, or nothing else could be the watermark.
func (l *deliveryLedger) firstFuture(cutoff time.Time) (first int, ok bool) {
	first = slices.IndexFunc(l.entries, func(e rss.Entry) bool { return e.Published.After(cutoff) })
	if first < 0 {
		first = len(l.entries)
	}
	return first, first > 0 && len(l.entries)-first <= maxFutureDated
}

// keepSentAside extends the entries set aside back over the already sent ones
// directly before them, no further than the watermark's entry, nor than LastSent
// has room for: a feed that dates every entry ahead would otherwise set aside
// more than LastSent can hold, and those it lost would be delivered again. The
// next delivery moves the watermark up to the entries left out.
func (l *deliveryLedger) keepSentAside(watermark int) {
	keys := 0
	for _, rec := range l.ids[l.futureFrom:] {
		keys += len(rec.keys)
	}
	for i := l.futureFrom - 1; i > watermark && l.sent(l.entries[i]); i-- {
		keys += len(l.ids[i].keys)
		if keys > maxLastSentPerFeed {
			return
		}
		l.futureFrom = i
	}
}

// isAside reports whether entry is one of those set aside. It compares the
// place in the fetch, not just the ID, which an ordinary entry may share.
func (l *deliveryLedger) isAside(entry rss.Entry) bool {
	return slices.ContainsFunc(l.entries[l.futureFrom:], func(e rss.Entry) bool {
		return e.Seq == entry.Seq && e.Published.Equal(entry.Published) && refOf(e) == refOf(entry)
	})
}

// undelivered is the fetch without the entries set aside that were already
// sent, which would otherwise take up the catch-up limit on every fetch.
func (l *deliveryLedger) undelivered() []rss.Entry {
	if l.futureFrom == len(l.entries) {
		return l.entries
	}
	out := slices.Clone(l.entries[:l.futureFrom])
	for _, entry := range l.entries[l.futureFrom:] {
		if !l.sent(entry) {
			out = append(out, entry)
		}
	}
	return out
}

// passOver records as sent the entries of trimmed (the oldest of undelivered,
// which the plan left out) that are set aside. They sort after the watermark,
// so the next fetch would deliver them otherwise.
func (l *deliveryLedger) passOver(trimmed []rss.Entry, now metav1.Time) {
	for _, entry := range trimmed[min(l.futureFrom, len(trimmed)):] {
		l.recordKeys(l.recordOf(entry), now)
	}
}

// prune caps LastSent at maxLastSentPerFeed, dropping the keys of entries past
// the watermark last, since nothing else says those were sent.
func (l *deliveryLedger) prune() {
	from := l.futureFrom
	if at := l.resume(); at.state == watermarkFound {
		from = min(from, at.index+1)
	}
	kept := map[string]metav1.Time{}
	for _, rec := range l.ids[from:] {
		for _, key := range rec.keys {
			if sentAt, ok := l.sentAtKey(key); ok && len(kept) < maxLastSentPerFeed {
				kept[key] = sentAt
				delete(l.fs.LastSent, key)
			}
		}
	}
	pruneLastSent(l.fs.LastSent, maxLastSentPerFeed-len(kept))
	for key, sentAt := range kept {
		l.recordKey(key, sentAt)
	}
}
