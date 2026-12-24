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

	"github.com/prometheus/client_golang/prometheus"
	"sigs.k8s.io/controller-runtime/pkg/metrics"

	v1beta1 "github.com/maverickd650-labs/rss2discord/api/v1beta1"
)

// Metric label names, shared across the vectors below and
// groupMetrics.forget so the strings live in exactly one place.
const (
	labelNamespace = "namespace"
	labelName      = "name"
	labelFeed      = "feed"
	labelOutcome   = "outcome"
	labelOperation = "operation"
)

// Outcome labels for feedOperationsTotal. One feed operation (fetch attempt
// or send attempt) is counted under exactly one of these per processFeed
// call, so an operator can see at a glance why a FeedGroup isn't posting
// without reading controller logs.
//
// fetch_error and send_error are further split by failureClass.metricReason
// (see classify.go) into fetch_error_<reason>/send_error_<reason> -- e.g.
// fetch_error_not_found vs. fetch_error_timeout -- so a feed stuck on a
// permanent 404 shows up as a distinct series rather than being
// indistinguishable from one flapping on timeouts. outcomeFetchError and
// outcomeSendError themselves are never recorded as an outcome value
// directly, only used as the label prefix; existing dashboards/alerts that
// matched the exact "fetch_error"/"send_error" values were updated to
// "fetch_error.*"/"send_error.*" since Prometheus label regex matches are
// fully anchored (see dist/chart).
const (
	outcomeSent        = "sent"
	outcomeFetchError  = "fetch_error"
	outcomeSendError   = "send_error"
	outcomeRenderError = "render_error"
	outcomeRateLimited = "rate_limited"
	// outcomeSkipped is an entry given up on (it kept failing to render or Discord
	// kept rejecting it) so it stops blocking the feed behind it (see attemptEntrySkipped).
	outcomeSkipped = "skipped"
)

// fetchErrorOutcome and sendErrorOutcome build the diversified outcome label
// for a classified fetch/send failure, e.g. "fetch_error_not_found".
func fetchErrorOutcome(class failureClass) string {
	return outcomeFetchError + "_" + class.metricReason
}

func sendErrorOutcome(class failureClass) string {
	return outcomeSendError + "_" + class.metricReason
}

// probeErrorOutcome is sendErrorOutcome for a failed probe, whose rate limit
// isn't resolved to an outcome of its own (see attemptProbeFailed).
func probeErrorOutcome(class failureClass) string {
	if class == classRateLimited {
		return outcomeRateLimited
	}
	return sendErrorOutcome(class)
}

// feedOperationsTotal counts feed fetch/send outcomes per FeedGroup, so
// `kubectl describe feedgroup` paired with this metric (or an alert on
// fetch_error/send_error rate) replaces having to grep controller logs to
// find out why a FeedGroup stopped posting. labelFeed identifies which
// feed within the group an outcome belongs to (its FeedSpec.Name) -- a
// FeedGroup can have up to 50 feeds
// (FeedGroupSpec.Feeds), so namespace/name alone can't tell an operator which
// one is failing without a status dive; PrometheusRule alerts surface it
// directly via $labels.feed.
var feedOperationsTotal = prometheus.NewCounterVec(
	prometheus.CounterOpts{
		Name: "rss2discord_feed_operations_total",
		Help: "Total number of RSS feed fetch/send operations processed, labeled by FeedGroup, feed identity (name or URL), and outcome.",
	},
	[]string{labelNamespace, labelName, labelFeed, labelOutcome},
)

// operation labels for feedRequestDuration, distinguishing the two outbound
// HTTP calls a reconcile makes per feed.
const (
	operationFetch = "fetch"
	operationSend  = "send"
)

// feedRequestDuration records how long the operator's outbound HTTP calls
// take, split by operation (the RSS fetch vs the Discord send), so the
// dashboard can surface slow feeds/webhooks and an alert can catch a feed
// host that has started hanging up to its timeout. Observed on both success
// and failure, since the latency of a failing request is itself diagnostic.
//
// Buckets is deliberately left unset: with NativeHistogramBucketFactor set
// and no classic Buckets, client_golang exports this as a native-only
// histogram (see prometheus.NewHistogram), so there's a single series per
// label set instead of a classic/native pair the dashboard would otherwise
// have to show twice.
var feedRequestDuration = prometheus.NewHistogramVec(
	prometheus.HistogramOpts{
		Name:                            "rss2discord_feed_request_duration_seconds",
		Help:                            "Duration of the operator's outbound HTTP requests, labeled by FeedGroup and operation (fetch/send).",
		NativeHistogramBucketFactor:     1.1,
		NativeHistogramMaxBucketNumber:  100,
		NativeHistogramMinResetDuration: time.Hour,
	},
	[]string{labelNamespace, labelName, labelOperation},
)

// feedLastSuccessTimestamp records the Unix time of the most recent
// successful check of any feed in a FeedGroup, so freshness can be alerted on
// as `time() - rss2discord_feed_last_success_timestamp_seconds`. It advances
// on any successful fetch -- including a 304 or a fetch with nothing new --
// not just one that resulted in a Discord delivery, so a quiet-but-healthy
// feed doesn't look stale just because it has nothing new to post.
var feedLastSuccessTimestamp = prometheus.NewGaugeVec(
	prometheus.GaugeOpts{
		Name: "rss2discord_feed_last_success_timestamp_seconds",
		Help: "Unix timestamp of the last successful check of this FeedGroup's feeds.",
	},
	[]string{labelNamespace, labelName},
)

// feedHealthy is 1 when a feed's persisted LastError is empty and 0 otherwise.
// Unlike feedOperationsTotal it is a state, not an event stream: a feed in
// permanent backoff is only retried every 10m, 20m ... up to 6h, so its error
// counter is flat for hours and any rate()-based alert resolves while the
// feed is still dead. Reading the state from Status.Feeds instead keeps
// reporting 0 for as long as the feed is broken (and across operator
// restarts). Labeled by feed identity (name or URL). Paused feeds have no
// series; see groupMetrics.syncFeedState.
var feedHealthy = prometheus.NewGaugeVec(
	prometheus.GaugeOpts{
		Name: "rss2discord_feed_healthy",
		Help: "1 if the feed's last check left no error in status, 0 otherwise (including feeds in backoff). Labeled by feed identity (name or URL). Absent for paused feeds.",
	},
	[]string{labelNamespace, labelName, labelFeed},
)

// feedLastCheckedTimestamp is the per-feed counterpart of
// feedLastSuccessTimestamp, parsed from FeedStatus.LastChecked (which only
// advances on a successful check). Per-feed so one healthy feed can't mask a
// stuck sibling; from persisted status so it is populated right after a
// restart. Labeled by feed identity (name or URL). No series exists for a
// feed that has never been checked.
var feedLastCheckedTimestamp = prometheus.NewGaugeVec(
	prometheus.GaugeOpts{
		Name: "rss2discord_feed_last_checked_timestamp_seconds",
		Help: "Unix timestamp of the last successful check of this feed, labeled by feed identity (name or URL). Absent until the feed has been checked, and for paused feeds.",
	},
	[]string{labelNamespace, labelName, labelFeed},
)

// messageOverflowChars records how many characters were trimmed from a
// rendered Discord message/embed-description/thread-name before it was
// clamped to fit Discord's length limits (discord.Fit, called from
// feedRenderer.build in render.go), observed per send attempt. Only actual overflows are observed -- the vast
// majority of entries render under the limit -- so histogram_count(rate(...))
// directly answers "how often does this FeedGroup's content get cut off,"
// rather than burying that signal in a sea of zero observations.
//
// Like feedRequestDuration, Buckets is left unset so this exports as a
// native-only histogram rather than a classic/native pair.
var messageOverflowChars = prometheus.NewHistogramVec(
	prometheus.HistogramOpts{
		Name:                            "rss2discord_message_overflow_chars",
		Help:                            "Characters trimmed from a rendered Discord message before it was clamped to fit Discord's length limits. Only recorded when content actually overflowed.",
		NativeHistogramBucketFactor:     1.1,
		NativeHistogramMaxBucketNumber:  100,
		NativeHistogramMinResetDuration: time.Hour,
	},
	[]string{labelNamespace, labelName},
)

// feedGroupReconcileDuration records the wall-clock time of a full Reconcile
// call (RSS fetch, send, and status write across every feed in the group),
// so a FeedGroup whose reconciles are creeping toward the requeue interval
// shows up before it starts missing its interval altogether.
// controller-runtime's own controller_runtime_reconcile_time_seconds covers
// this at the per-controller level but is classic-only and not labeled by
// FeedGroup, so this is the value-add: a native-only series (Buckets left
// unset, see feedRequestDuration) an operator can filter to one misbehaving
// group.
var feedGroupReconcileDuration = prometheus.NewHistogramVec(
	prometheus.HistogramOpts{
		Name:                            "rss2discord_feedgroup_reconcile_duration_seconds",
		Help:                            "Duration of a full FeedGroup reconcile, covering every feed's fetch and send.",
		NativeHistogramBucketFactor:     1.1,
		NativeHistogramMaxBucketNumber:  100,
		NativeHistogramMinResetDuration: time.Hour,
	},
	[]string{labelNamespace, labelName},
)

// metricScope says which labels identify a series in a vector.
type metricScope int

const (
	// scopePerGroup vectors are keyed by namespace/name only.
	scopePerGroup metricScope = iota
	// scopePerFeed vectors also carry labelFeed, so a single feed's series
	// can be dropped without touching the rest of its group.
	scopePerFeed
)

// metricVec is what every vector here has in common: it can be registered and
// can drop the series matching a subset of its labels.
type metricVec interface {
	prometheus.Collector
	DeletePartialMatch(labels prometheus.Labels) int
}

// allMetrics is the single list of this package's Prometheus vectors. Both
// registration and cleanup loop over it, so a new vector is added in exactly
// one place and cannot be registered but forgotten on group/feed removal.
var allMetrics = []struct {
	vec   metricVec
	scope metricScope
}{
	{feedOperationsTotal, scopePerFeed},
	{feedRequestDuration, scopePerGroup},
	{feedLastSuccessTimestamp, scopePerGroup},
	{feedHealthy, scopePerFeed},
	{feedLastCheckedTimestamp, scopePerFeed},
	{messageOverflowChars, scopePerGroup},
	{feedGroupReconcileDuration, scopePerGroup},
}

// groupMetrics is the one handle through which a FeedGroup's metric series are
// written and removed. Nothing else in the package touches the vectors, which
// keeps label order and cleanup in one file.
type groupMetrics struct {
	namespace, name string
}

// metricsFor returns the handle for feedGroup.
func metricsFor(feedGroup *v1beta1.FeedGroup) groupMetrics {
	return groupMetrics{namespace: feedGroup.Namespace, name: feedGroup.Name}
}

// operation counts one fetch/send outcome for a feed. feedAttempt.record is
// its only caller, so every counted outcome goes through the retry policy.
func (m groupMetrics) operation(feed, outcome string) {
	feedOperationsTotal.WithLabelValues(m.namespace, m.name, feed, outcome).Inc()
}

// requestDuration records how long one outbound HTTP call took. Only the timed
// port wrappers call it.
func (m groupMetrics) requestDuration(operation string, d time.Duration) {
	feedRequestDuration.WithLabelValues(m.namespace, m.name, operation).Observe(d.Seconds())
}

// checkSucceeded advances feedLastSuccessTimestamp: a feed in the group was
// successfully checked, whether or not it had anything new to send.
func (m groupMetrics) checkSucceeded(at time.Time) {
	feedLastSuccessTimestamp.WithLabelValues(m.namespace, m.name).Set(float64(at.Unix()))
}

// overflow records the characters trimmed from one rendered message.
func (m groupMetrics) overflow(chars int) {
	messageOverflowChars.WithLabelValues(m.namespace, m.name).Observe(float64(chars))
}

// reconcileDuration records the wall-clock time of one full Reconcile.
func (m groupMetrics) reconcileDuration(d time.Duration) {
	feedGroupReconcileDuration.WithLabelValues(m.namespace, m.name).Observe(d.Seconds())
}

// forget drops every series for a FeedGroup that no longer exists. Without it
// a deleted FeedGroup's series linger in the registry until the controller
// restarts -- harmless for the counters, but actively misleading for
// feedLastSuccessTimestamp, which would otherwise report a frozen "last
// checked" forever and trip any freshness alert built on it.
func (m groupMetrics) forget() {
	labels := prometheus.Labels{labelNamespace: m.namespace, labelName: m.name}
	for _, e := range allMetrics {
		e.vec.DeletePartialMatch(labels)
	}
}

// forgetFeed drops every series for a single feed within the group, for a feed
// removed from the group's spec. Only the per-feed vectors carry labelFeed.
func (m groupMetrics) forgetFeed(feed string) {
	labels := prometheus.Labels{
		labelNamespace: m.namespace, labelName: m.name, labelFeed: feed,
	}
	for _, e := range allMetrics {
		if e.scope == scopePerFeed {
			e.vec.DeletePartialMatch(labels)
		}
	}
}

// syncFeedState sets feedHealthy and feedLastCheckedTimestamp for
// every feed from the FeedGroup's persisted Status.Feeds. It runs on every
// reconcile (from groupSync settlement), including ones that skip a feed as
// not-due or in backoff, which is the point: the values describe what status
// says now rather than what this reconcile happened to do.
//
// Series are removed rather than set to a placeholder where there is nothing
// truthful to report: a paused feed isn't expected to be checked, so both
// series are dropped (a feed paused while broken would otherwise alert
// forever), and an empty or unparsable LastChecked yields no timestamp series
// so a feed that simply hasn't been checked yet can't look 50 years stale.
func (m groupMetrics) syncFeedState(feedGroup *v1beta1.FeedGroup) {
	paused := make(map[string]bool, len(feedGroup.Spec.Feeds))
	suspended := feedGroup.Spec.Suspend
	for _, feed := range feedGroup.Spec.Feeds {
		paused[feed.Name] = feed.Suspend || suspended
	}

	for i := range feedGroup.Status.Feeds {
		fs := &feedGroup.Status.Feeds[i]
		id := fs.Name
		check := checkOf(fs)
		ns, name := m.namespace, m.name
		if paused[id] {
			feedHealthy.DeleteLabelValues(ns, name, id)
			feedLastCheckedTimestamp.DeleteLabelValues(ns, name, id)
			continue
		}

		healthy := 0.0
		if !check.failed() {
			healthy = 1
		}
		feedHealthy.WithLabelValues(ns, name, id).Set(healthy)

		if last, ok := check.lastChecked(); ok {
			feedLastCheckedTimestamp.WithLabelValues(ns, name, id).Set(float64(last.Unix()))
		} else {
			feedLastCheckedTimestamp.DeleteLabelValues(ns, name, id)
		}
	}
}

func init() {
	for _, e := range allMetrics {
		metrics.Registry.MustRegister(e.vec)
	}
}
