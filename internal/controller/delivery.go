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
	"net/http"
	"slices"

	logf "sigs.k8s.io/controller-runtime/pkg/log"

	"github.com/maverickd650-labs/rss2discord/internal/discord"
	"github.com/maverickd650-labs/rss2discord/internal/rss"
)

// maxRejectedAttempts is how many times Discord must reject an entry (see
// isRejected) before delivery tries the entries behind it. Only that entry's own
// rejections count (see retryState.rejected).
// It is not spec.retries, which counts transient failures: a rejection backs
// off exponentially from the first one, so a high spec.retries would hold the
// feed for days.
const maxRejectedAttempts = 3

// maxRejectedProbes bounds how many later entries the first probing reconcile
// posts to find one Discord accepts (entries that fail to render cost no
// request and don't count), so a feed whose every message is rejected (a bad
// avatarURL, say) costs a handful of requests per backoff, not one per entry.
// Each later rejection of the same entry raises the bound by as much again, up
// to maxRejectedProbesCap (see rejectedProbes): with a fixed bound, a run of
// more rejected entries than that would block the feed for good.
const (
	maxRejectedProbes    = 5
	maxRejectedProbesCap = 50
)

// rejectedProbes is how many later entries may be rejected in one reconcile
// that probes past an entry Discord has rejected the given number of times (at
// least maxRejectedAttempts).
func rejectedProbes(rejections int32) int {
	return int(min(maxRejectedProbes*int64(rejections-maxRejectedAttempts+1), maxRejectedProbesCap))
}

// entryDelivery is the per-entry send loop of one feed's sync: it scans the
// entries of syncer (see feedSync.entries), sending each not-yet-sent entry
// that passes the filter and recording every outcome with attempt. It owns the
// policy that ends or continues the scan -- stop on the first failure, skip an
// entry that keeps failing to render or that Discord keeps rejecting -- so that
// policy is written once, here, rather than split across the renderer, the sync
// and the attempt.
type entryDelivery struct {
	renderer *feedRenderer
	syncer   *feedSync
	attempt  feedAttempt
	sender   MessageSender
	metrics  groupMetrics
}

// run scans the entries. The first rendering or delivery failure ends the
// scan, unless it is a render failure that qualifies for skipping (see
// renderFailed) or a rejection a later entry got past (see sendFailed), and its
// verdict is the result; a scan that gets through every entry has the zero
// verdict.
//
// A failure stops the feed's remaining entries for this reconcile rather than
// letting the scan carry on: entries are sent oldest-to-newest, and a later
// entry's success advances LastSeenEntry past everything up to it. If the scan
// kept going past a failed entry, a subsequent success would push the watermark
// past it too, and the next reconcile's forward-scan would then treat it as
// "already handled" and never attempt it again -- silently dropping it for
// good. Stopping keeps the watermark from ever skipping an unresolved entry; it
// just means later entries in the same feed wait behind this one instead of
// jumping ahead.
func (d entryDelivery) run(ctx context.Context) attemptVerdict {
	entries := d.syncer.entries()
	for i, entry := range entries {
		if !d.wanted(entry) {
			continue
		}
		if verdict, resolved := d.deliver(ctx, entry, entries[i+1:]); !resolved {
			return verdict
		}
	}
	return attemptVerdict{}
}

// wanted reports whether entry is still to be delivered: not sent yet, and let
// through by the feed's filter.
func (d entryDelivery) wanted(entry rss.Entry) bool {
	return !d.syncer.sent(entry) && d.renderer.matches(entry)
}

// deliver renders and sends entry; later is the rest of the scan. resolved says
// the entry was sent or skipped, so the scan carries on; otherwise it must stop
// with the returned verdict.
func (d entryDelivery) deliver(ctx context.Context, entry rss.Entry, later []rss.Entry) (verdict attemptVerdict, resolved bool) {
	msg, overflow, err := d.renderer.build(entry)
	if err != nil {
		return d.renderFailed(ctx, entry, err)
	}
	if err := d.send(ctx, msg, overflow); err != nil {
		return d.sendFailed(ctx, entry, err, later)
	}
	d.syncer.markHandled(entry)
	d.attempt.record(attemptOutcome{kind: attemptSent}, nil)
	return attemptVerdict{}, true
}

// send makes one send attempt. The overflow is recorded per attempt, before the
// outcome is known, so a retried entry counts again; renders that are never
// sent (see entryDelivery.otherEntryRenders) are not observed.
func (d entryDelivery) send(ctx context.Context, msg discord.Message, overflow int) error {
	if overflow > 0 {
		d.metrics.overflow(overflow)
	}
	return d.sender.SendMessage(ctx, msg)
}

// isRejected reports whether err is Discord refusing the message itself (HTTP
// 400), the one send failure an entry's own content can cause. Every other
// failure is about the webhook, the network or Discord, whatever the entry.
func isRejected(err error) bool {
	statusErr, ok := errors.AsType[*discord.HTTPStatusError](err)
	return ok && statusErr.StatusCode == http.StatusBadRequest
}

// sendFailed applies the send-failure policy to entry, whose send failed with
// err; later is the rest of the scan. It records the failure, and the scan must
// stop with the returned verdict unless skipped is true: Discord has rejected
// the entry maxRejectedAttempts times and sendPast got a later one delivered.
//
// Discord rate limits are per-webhook, so once one entry is limited every
// further POST this reconcile would 429 too: the scan stops, the unsent entries
// stay pending (validators aren't persisted) and are retried after the requeue
// backs off for the verdict's retryAfter.
func (d entryDelivery) sendFailed(ctx context.Context, entry rss.Entry, err error, later []rss.Entry) (verdict attemptVerdict, skipped bool) {
	logf.FromContext(ctx).Error(err, "failed to send Discord message", "url", d.renderer.feed.URL)
	verdict = d.attempt.record(attemptOutcome{kind: attemptSendFailed}, err)
	if !isRejected(err) {
		return verdict, false
	}
	rejections := d.attempt.rejected(d.syncer.keys(entry))
	if rejections < maxRejectedAttempts {
		return verdict, false
	}
	probe, skipped := d.sendPast(ctx, undeliverable{entry: entry, err: err}, later, rejectedProbes(rejections))
	if skipped {
		return attemptVerdict{}, true
	}
	return verdict.fold(probe), false
}

// undeliverable is an entry delivery could not get through, and why: a rejected
// send, or a *renderError.
type undeliverable struct {
	entry rss.Entry
	err   error
}

// renderError marks a probe's failure to render, as opposed to its send.
type renderError struct{ err error }

func (e *renderError) Error() string { return e.err.Error() }

func (e *renderError) Unwrap() error { return e.err }

func isRenderError(err error) bool {
	_, ok := errors.AsType[*renderError](err)
	return ok
}

// sendPast posts the entries behind first, which Discord keeps rejecting, until
// one is accepted. That delivery is what proves the problem is first's content
// and not the feed's configuration (a bad avatarURL gets every message
// rejected), so only then is first given up on, together with any entry passed
// on the way that failed to render or was rejected too (see giveUp).
//
// If none is accepted nothing is marked and every entry is held: when no later
// entry is left, maxProbes sends were rejected, or a send failed for
// any other reason, which says nothing about first. The verdict then carries a
// rate limit the probe ran into.
func (d entryDelivery) sendPast(ctx context.Context, first undeliverable, later []rss.Entry, maxProbes int) (verdict attemptVerdict, skipped bool) {
	passed := []undeliverable{first}
	for _, entry := range slices.DeleteFunc(slices.Clone(later), func(e rss.Entry) bool { return !d.wanted(e) }) {
		err := d.probe(ctx, entry)
		if err == nil {
			d.giveUp(ctx, passed, entry)
			return attemptVerdict{}, true
		}
		verdict = verdict.fold(d.probeFailed(err))
		passed = append(passed, undeliverable{entry: entry, err: err})
		if !keepProbing(passed, maxProbes) {
			break
		}
	}
	return verdict, false
}

// probeFailed records a failed probe send; a probe that failed to render sent
// nothing, so there is nothing to count.
func (d entryDelivery) probeFailed(err error) attemptVerdict {
	if isRenderError(err) {
		return attemptVerdict{}
	}
	return d.attempt.record(attemptOutcome{kind: attemptProbeFailed}, err)
}

// keepProbing reports whether sendPast should try another entry after passed,
// the entry it started from and the failed probes: the last failure must be the
// entry's own, and fewer than maxProbes sends rejected.
func keepProbing(passed []undeliverable, maxProbes int) bool {
	last := passed[len(passed)-1].err
	if isRenderError(last) {
		return true
	}
	rejections := 0
	for _, u := range passed[1:] {
		if isRejected(u.err) {
			rejections++
		}
	}
	return isRejected(last) && rejections < maxProbes
}

// probe renders and sends entry without recording anything; a failure to render
// is a *renderError.
func (d entryDelivery) probe(ctx context.Context, entry rss.Entry) error {
	msg, overflow, err := d.renderer.build(entry)
	if err != nil {
		return &renderError{err}
	}
	return d.send(ctx, msg, overflow)
}

// giveUp skips the entries passed, now that delivered, which is behind them, was
// accepted. All are marked handled before anything is recorded, delivered last,
// which leaves the watermark on it.
func (d entryDelivery) giveUp(ctx context.Context, passed []undeliverable, delivered rss.Entry) {
	for _, u := range passed {
		d.syncer.markHandled(u.entry)
	}
	d.syncer.markHandled(delivered)

	log := logf.FromContext(ctx)
	for _, u := range passed {
		log.Error(u.err, "skipping undeliverable entry: a later one was delivered",
			"url", d.renderer.feed.URL, "entry", d.syncer.identity(u.entry))
		d.attempt.record(attemptOutcome{kind: attemptEntrySkipped, entry: u.entry.Title, rejected: !isRenderError(u.err)}, u.err)
	}
	d.attempt.record(attemptOutcome{kind: attemptSent}, nil)
}

// renderFailed applies the render-failure policy to entry, which failed to
// render with err. It records the failure and, when the entry qualifies for
// skipping, marks it handled and records the skip, reporting skipped = true so
// the scan carries on. Otherwise the scan must stop with the returned verdict.
func (d entryDelivery) renderFailed(ctx context.Context, entry rss.Entry, err error) (verdict attemptVerdict, skipped bool) {
	log := logf.FromContext(ctx)
	feed := d.renderer.feed

	log.Error(err, "failed to render Discord message", "url", feed.URL)
	// A render error is deterministic for a given entry+template, so
	// once retries are exhausted, retrying forever would just spin
	// at RetryInterval without ever making progress. The attempt
	// surfaces an Event instead of looping indefinitely, the
	// reconcile RetryCount first reaches maxRetries.
	verdict = d.attempt.record(attemptOutcome{kind: attemptRenderFailed}, err)
	if d.attempt.pastRetryLimit() && d.otherEntryRenders(entry) {
		// Retries were exhausted a full reconcile ago and the entry
		// still can't render, yet a sibling entry renders fine with
		// the same templates: the problem is this entry's content, it
		// never will render, and holding the watermark here would
		// block every newer entry behind it forever. Drop it and carry
		// on. If no entry renders, the templates themselves are broken
		// and skipping would just drain the feed, so keep holding.
		log.Error(err, "skipping entry after exhausting retries", "url", feed.URL, "entry", d.syncer.identity(entry))
		d.syncer.markHandled(entry)
		d.attempt.record(attemptOutcome{kind: attemptEntrySkipped, entry: entry.Title}, err)
		return attemptVerdict{}, true
	}
	return verdict, false
}

// otherEntryRenders reports whether any entry other than skip renders
// successfully with the feed's templates, which distinguishes "this entry is
// the problem" from "the template is broken for everything". It scans the
// sync's render evidence (see feedSync.renderEvidence: the plan's whole window,
// before-the-watermark and already-sent entries included, catch-up-trimmed ones
// not), skipping ones the filter rejects: an entry that would
// never be delivered is no evidence the templates work for those that would.
// skip is excluded by identity.
func (d entryDelivery) otherEntryRenders(skip rss.Entry) bool {
	skipID := d.syncer.identity(skip)
	for _, other := range d.syncer.renderEvidence() {
		if d.syncer.identity(other) == skipID || !d.renderer.matches(other) {
			continue
		}
		if _, _, err := d.renderer.build(other); err == nil {
			return true
		}
	}
	return false
}
