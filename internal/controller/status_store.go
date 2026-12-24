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
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/maverickd650-labs/rss2discord/api/v1beta1"
	acv1beta1 "github.com/maverickd650-labs/rss2discord/api/v1beta1/applyconfiguration/api/v1beta1"
	apimeta "k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

// maxStatusTextBytes bounds free-text status fields (FeedStatus.LastError,
// LastSeenEntry and condition messages). FeedGroup.Status lives in a single
// etcd object (~1.5MB hard limit) and holds up to 50 feeds, so unbounded
// error strings or identifiers copied from feeds/servers could otherwise push
// it over and make every status write fail. Byte-based, so it also satisfies
// the CRD's character-based MaxLength.
const maxStatusTextBytes = 2048

// maxConditionMessageBytes is the tighter cap for per-feed condition
// messages, which duplicate LastError and are stored twice per feed.
const maxConditionMessageBytes = 1024

// maxETagChars and maxLastModifiedChars are the CRD's MaxLength for
// FeedStatus.ETag and FeedStatus.LastModified, which count characters, not
// bytes. See storableValidator.
const (
	maxETagChars         = 256
	maxLastModifiedChars = 64
)

// The API server rejects a status write as a whole if any one string in it is
// unacceptable, and a rejected write loses the record of every entry the pass
// posted, for all of the group's feeds, so they are posted again on each retry.
// Every string a feed or its server controls must therefore be made storable
// before it reaches FeedGroup.Status: text by clampText, an entry's identity by
// clampWatermark, a cache validator by storableValidator.

// unstorableRune reports whether a server-side apply can't store r as it is.
// The API server decodes the patch as YAML, which rejects control characters
// and the noncharacters U+FFFE and U+FFFF, failing the whole write, and folds
// the C1 control U+0085 (a line break) into a space, so an identity would no
// longer match itself. encoding/json escapes the control characters below
// U+0020, but sends DEL, the C1 controls and the noncharacters as they are.
func unstorableRune(r rune) bool {
	return r >= 0x7F && r <= 0x9F || r == 0xFFFE || r == 0xFFFF
}

// hasUnstorableRune reports whether s contains an unstorableRune.
func hasUnstorableRune(s string) bool {
	return strings.ContainsFunc(s, unstorableRune)
}

// storableValidator returns the cache validator v, or "" when it is longer than
// maxChars characters or has an unstorableRune. A validator is only useful
// verbatim, so one that can't be stored is dropped rather than shortened. A
// feed left with neither validator is downloaded in full on each check.
func storableValidator(v string, maxChars int) string {
	if utf8.RuneCountInString(v) > maxChars || hasUnstorableRune(v) {
		return ""
	}
	return v
}

// clampText makes s storable as free text: it replaces each unstorableRune with
// U+FFFD, then truncates s to at most max bytes without splitting a UTF-8
// sequence, marking the cut with an ellipsis.
// max must be at least the ellipsis's three-byte UTF-8 length.
func clampText(s string, max int) string {
	if hasUnstorableRune(s) {
		s = strings.Map(func(r rune) rune {
			if unstorableRune(r) {
				return utf8.RuneError
			}
			return r
		}, s)
	}
	if len(s) <= max {
		return s
	}
	const ellipsis = "…"
	cut := max - len(ellipsis)
	for cut > 0 && !utf8.RuneStart(s[cut]) {
		cut--
	}
	return s[:cut] + ellipsis
}

// errText is err's message bounded for storage in FeedStatus.LastError.
func errText(err error) string {
	return clampText(err.Error(), maxStatusTextBytes)
}

// ensureFeedStatuses rebuilds feedGroup.Status.Feeds to have exactly one
// entry per feed in feedGroup.Spec.Feeds, in spec order: existing entries are
// matched up by Name, new feeds get a fresh entry, and entries for feeds no
// longer in the spec are dropped. That one pass both initializes status on a
// fresh FeedGroup and prunes the stale entries a removed feed leaves behind
// (the same unbounded-growth problem maxLastSentPerFeed guards against one
// level down), so this is the only place that needs to know about every
// per-feed status field. Suspended feeds still get an entry, since they're
// still part of the spec.
//
// A feed whose URL changed keeps its delivery history (LastSeenEntry,
// LastSent, Initialized), since the name says it is the same feed, but loses
// its conditional-GET validators: an ETag or Last-Modified belongs to the
// server that issued it, and sending one to a different URL could earn a 304
// that silently stops delivery.
//
// Rebuilding in spec order also keeps Status.Feeds' order stable across
// reconciles whenever the spec doesn't change, which apiequality.Semantic.DeepEqual
// (used by groupSync settlement to skip no-op writes) needs to avoid seeing a
// reordered-but-otherwise-identical slice as a change. Retained entries have
// nil LastSent maps initialized, LastError bounded, and oversized
// LastSeenEntry values replaced by clampWatermark digests. It returns the
// names it pruned, sorted, so the caller can drop their metric series; it
// does not touch Prometheus.
func ensureFeedStatuses(feedGroup *v1beta1.FeedGroup) []string {
	existing := make(map[string]v1beta1.FeedStatus, len(feedGroup.Status.Feeds))
	for _, fs := range feedGroup.Status.Feeds {
		existing[fs.Name] = fs
	}

	rebuilt := make([]v1beta1.FeedStatus, 0, len(feedGroup.Spec.Feeds))
	for _, feed := range feedGroup.Spec.Feeds {
		fs, ok := existing[feed.Name]
		if !ok {
			fs = v1beta1.FeedStatus{Name: feed.Name}
		}
		delete(existing, feed.Name)
		if fs.URL != feed.URL {
			// Nothing the old URL's server said applies to the new one:
			// drop its validators, its check time (so the new URL is due
			// now) and its retry state.
			fs.URL = feed.URL
			fs.ETag = ""
			fs.LastModified = ""
			fs.LastChecked = nil
			retryStateOf(&fs).clear()
		}
		if fs.LastSent == nil {
			fs.LastSent = map[string]metav1.Time{}
		}
		// Normalize values stored before these fields were bounded; an
		// oversized one would be rejected by the CRD schema on every write.
		fs.LastError = clampText(fs.LastError, maxStatusTextBytes)
		fs.LastSeenEntry = clampWatermark(fs.LastSeenEntry)
		rebuilt = append(rebuilt, fs)
	}
	feedGroup.Status.Feeds = rebuilt

	// Whatever is left in existing was dropped from the spec.
	return slices.Sorted(maps.Keys(existing))
}

// feedStatusFor returns a pointer to the FeedStatus for the feed called name,
// or nil if absent (ensureFeedStatuses runs once at the start of every
// Reconcile and creates an entry for every feed in Spec.Feeds, so any name
// drawn from Spec.Feeds is guaranteed to be found).
func feedStatusFor(feedGroup *v1beta1.FeedGroup, name string) *v1beta1.FeedStatus {
	for i := range feedGroup.Status.Feeds {
		if feedGroup.Status.Feeds[i].Name == name {
			return &feedGroup.Status.Feeds[i]
		}
	}
	return nil
}

// setSemanticCondition updates a condition while reporting only semantic changes
// (a new condition, or a change in Status, Reason or clamped Message).
// ObservedGeneration is still advanced by SetStatusCondition, but does not by
// itself warrant a transition Event.
func setSemanticCondition(conditions *[]metav1.Condition, condition metav1.Condition) bool {
	condition.Message = clampText(condition.Message, maxConditionMessageBytes)
	previous := apimeta.FindStatusCondition(*conditions, condition.Type)
	changed := previous == nil || previous.Status != condition.Status ||
		previous.Reason != condition.Reason || previous.Message != condition.Message
	apimeta.SetStatusCondition(conditions, condition)
	return changed
}

// setFeedCondition updates one feed's Conditions through setSemanticCondition,
// so call sites read as "what happened" rather than repeating the metav1.Condition
// literal at every place a fetch/render/send outcome updates Reachable or Delivered.
// It reports semantic changes (Status, Reason or Message), allowing a config error
// to emit a one-time Event without treating an ObservedGeneration update as a transition.
func setFeedCondition(fs *v1beta1.FeedStatus, condType string, status metav1.ConditionStatus, reason, message string, generation int64) bool {
	return setSemanticCondition(&fs.Conditions, metav1.Condition{
		Type:               condType,
		Status:             status,
		Reason:             reason,
		Message:            message,
		ObservedGeneration: generation,
	})
}

// statusFieldOwner names this controller as the field manager for
// server-side apply status writes. It matches the event recorder's source
// name in SetupWithManager, since both identify the same actor.
const statusFieldOwner = "feedgroup-controller"

// statusWriteTimeout bounds one status write, which runs detached from the
// reconcile context's cancellation (see applyStatus).
const statusWriteTimeout = 10 * time.Second

// applyStatus persists feedGroup's status via server-side apply rather than
// a whole-object Status().Update. FeedGroupStatus.Feeds is listType=map,
// listMapKey=name, so entries merge (and prune, for feeds no longer sent
// in the apply) by name instead of by slice position -- and, more broadly,
// SSA lets this controller declare itself owner of exactly the status
// fields it manages instead of unconditionally overwriting the whole
// subresource, which is what removes the conflict-retry churn Update()
// incurs once reconciles run with concurrency > 1.
//
// This controller is the sole writer of FeedGroup.Status, so ForceOwnership
// is safe here: there's no other field manager whose fields could be
// clobbered.
//
// The request body is a generated ApplyConfiguration (api/v1beta1/
// applyconfiguration, from `mise run generate`) carrying only name,
// namespace, apiVersion/kind and status. Unlike patching with the typed
// object, it never sends managedFields or a resourceVersion, so there's
// nothing to scrub first and no optimistic-concurrency precondition to
// trip: field-ownership merging, not "did anything else change first", is
// what decides whether this write succeeds.
//
// The write runs on a context detached from ctx's cancellation (values such
// as the logger and trace span still flow) and bounded by statusWriteTimeout.
// A status write follows a pass that may already have posted entries to
// Discord; if the manager is shutting down, a cancelled reconcile context
// would fail the write, drop those entries' LastSent/watermark record and get
// them re-posted after a restart. Every status write goes through here, so
// this is the one place that detaches.
// Status conversion errors and errors from the API write are returned unchanged.
func (r *FeedGroupReconciler) applyStatus(ctx context.Context, feedGroup *v1beta1.FeedGroup) error {
	status, err := statusApplyConfiguration(&feedGroup.Status)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), statusWriteTimeout)
	defer cancel()
	return r.Status().Apply(ctx,
		acv1beta1.FeedGroup(feedGroup.Name, feedGroup.Namespace).WithStatus(status),
		client.FieldOwner(statusFieldOwner), client.ForceOwnership)
}

// statusApplyConfiguration converts status into its generated
// ApplyConfiguration by round-tripping it through JSON. The two types share
// field names and json tags by construction (both come from the same
// FeedGroupStatus definition), so this carries every field across --
// including ones added later -- without a hand-maintained With*() builder
// chain that would silently drop a new status field until someone
// remembered to wire it in. The round trip also preserves omitempty exactly:
// a field the typed status omits is absent from the apply, so this manager
// releases it and the API server removes it, just as before.
// JSON encoding or decoding errors return nil and a wrapped error. Encoding
// has no failing input today (every FeedGroupStatus field is a plain string,
// number, bool or time), so both steps share one error path rather than
// keeping a branch no input can reach.
func statusApplyConfiguration(status *v1beta1.FeedGroupStatus) (*acv1beta1.FeedGroupStatusApplyConfiguration, error) {
	ac := &acv1beta1.FeedGroupStatusApplyConfiguration{}
	raw, err := json.Marshal(status)
	if err == nil {
		err = json.Unmarshal(raw, ac)
	}
	if err != nil {
		return nil, fmt.Errorf("converting FeedGroup status to an apply configuration: %w", err)
	}
	return ac, nil
}
