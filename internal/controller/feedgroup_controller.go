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
	"iter"
	goruntime "runtime"
	"runtime/debug"
	"sync"
	"time"

	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/tools/events"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/builder"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller"
	"sigs.k8s.io/controller-runtime/pkg/handler"
	logf "sigs.k8s.io/controller-runtime/pkg/log"
	"sigs.k8s.io/controller-runtime/pkg/predicate"

	"github.com/maverickd650-labs/rss2discord/api/v1beta1"
	"github.com/maverickd650-labs/rss2discord/internal/discord"
	"github.com/maverickd650-labs/rss2discord/internal/rss"
)

// maxConcurrentFetches bounds how many feeds a single reconcile fetches, or
// holds fetched and not yet handled, at once (see fetchAsCompleted). Feeds.MaxItems
// caps the list at 50 (see FeedGroupSpec), but without this a FeedGroup at that
// cap would open 50 simultaneous outbound connections every reconcile and keep
// 50 feeds' entries in memory.
const maxConcurrentFetches = 10

// FeedGroupReconciler reconciles a FeedGroup object
type FeedGroupReconciler struct {
	client.Client
	Scheme               *runtime.Scheme
	RSSClient            FeedFetcher
	DiscordClientBuilder func(webhookURL string) MessageSender
	Recorder             events.EventRecorder
	// MaxConcurrentReconciles bounds how many FeedGroups this controller
	// reconciles in parallel. Each reconcile only does outbound HTTP I/O
	// (RSS fetch, Discord send) against a FeedGroup-local status snapshot,
	// so multiple FeedGroups can safely reconcile concurrently; left at the
	// zero value, controller-runtime defaults this to 1, preserving the
	// historical single-worker behavior.
	MaxConcurrentReconciles int
	// WatchWebhookSecrets wakes a FeedGroup as soon as its webhook Secret
	// changes (see noteWebhookSecretVersion), via a metadata-only Secret
	// watch. It needs list/watch on Secrets, so it is off unless that grant is
	// wanted: the Helm chart turns it on with a namespace-scoped install
	// (rbac.watchNamespaces), where the grant is scoped to those namespaces
	// too. Without it the change is still noticed, on the group's next
	// scheduled reconcile, with only get on Secrets.
	WatchWebhookSecrets bool

	// defaultsOnce guards withDefaults.
	defaultsOnce sync.Once
}

// +kubebuilder:rbac:groups=rss2discord.maverickd650.dev,resources=feedgroups,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=rss2discord.maverickd650.dev,resources=feedgroups/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=rss2discord.maverickd650.dev,resources=feedgroups/finalizers,verbs=update
// +kubebuilder:rbac:groups="",resources=secrets,verbs=get
// +kubebuilder:rbac:groups="",resources=events,verbs=create;patch
// +kubebuilder:rbac:groups=events.k8s.io,resources=events,verbs=create;patch

// Reconcile is part of the main kubernetes reconciliation loop which aims to
// move the current state of the cluster closer to the desired state. For one
// FeedGroup it opens the status lifecycle (openGroupSync), resolves the
// webhook (webhook), builds the timed clients (clientsFor), runs the pure middle
// (reconcilePass: planFeeds, fetchAsCompleted, the processFeed fold), and settles
// status and the next requeue (settlePass/settleWebhookError/settlePanic). The
// Kubernetes I/O stays here.
func (r *FeedGroupReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	log := logf.FromContext(ctx).WithValues("feedgroup", req.NamespacedName)
	ctx = logf.IntoContext(ctx, log)

	reconcileStart := time.Now()

	var feedGroup v1beta1.FeedGroup
	if err := r.Get(ctx, req.NamespacedName, &feedGroup); err != nil {
		if apierrors.IsNotFound(err) {
			// The FeedGroup is gone; drop its metric series so a deleted
			// group can't leave a stale feedLastSuccessTimestamp behind.
			groupMetrics{namespace: req.Namespace, name: req.Name}.forget()
			return ctrl.Result{}, nil
		}
		log.Error(err, "failed to get FeedGroup")
		return ctrl.Result{}, err
	}

	// Timed from here, not from the top of Reconcile, so a deleted FeedGroup
	// never re-creates its just-dropped feedGroupReconcileDuration series via
	// a deferred Observe running after groupMetrics.forget above.
	defer func() {
		groupMetrics{namespace: req.Namespace, name: req.Name}.reconcileDuration(time.Since(reconcileStart))
	}()

	gs := r.openGroupSync(&feedGroup)

	if feedGroup.Spec.Suspend {
		log.Info("FeedGroup is suspended; skipping reconciliation")
		return gs.settleSuspend(ctx)
	}

	webhookURL, err := r.webhook(ctx, &feedGroup)
	if err != nil {
		return gs.settleWebhookError(ctx, err)
	}

	rssClient, discordClient := r.clientsFor(&feedGroup, webhookURL)

	// An unparsable Interval is reported by groupSync settlement below; the
	// pass only uses the cadence's default for the due check.
	verdict, plan, panicked := containedPass(ctx, groupPass{
		group: &feedGroup, fetcher: rssClient, sender: discordClient, recorder: r.Recorder,
		cadence: gs.cadence, now: time.Now().UTC(), force: gs.specChanged, checkpoint: gs.checkpoint,
	})
	if panicked != nil {
		// Write what the pass got done, then fail the reconcile as the panic
		// would have: controller-runtime logs it and requeues with backoff.
		// The pass stopped at the panicking feed, so the feeds it had not
		// got to are not observed at this generation: ObservedGeneration
		// stays put, and a spec change still forces them due on the retry.
		return ctrl.Result{}, errors.Join(panicked, gs.settlePanic(ctx, panicked))
	}

	return gs.settlePass(ctx, plan, verdict)
}

// groupPass is everything reconcilePass needs to run one reconcile's pass over
// a FeedGroup.
type groupPass struct {
	group   *v1beta1.FeedGroup
	fetcher FeedFetcher
	// sender delivers messages to the group's webhook.
	sender MessageSender
	// recorder receives the Warning Events; nil drops them.
	recorder events.EventRecorder
	cadence  cadence
	now      time.Time
	// force (a spec change) makes every non-backed-off feed due.
	force bool
	// checkpoint saves the group's status part-way through the pass; nil saves
	// nothing until the pass is settled. See reconcilePass.
	checkpoint func(context.Context)
}

// reconcilePass is the pure middle of a reconcile, once the webhook is
// resolved: plan which feeds are due (planFeeds), fetch them concurrently
// (fetchAsCompleted), and fold each through processFeed as its fetch finishes,
// whatever its place in the spec. It does no Kubernetes I/O itself, so tests
// drive it with fakes of the ports. The returned plan carries, as of the end of
// the pass, the wake time of feeds skipped as not yet due and of feeds whose
// server asked for a wait; the verdict is the fold of the feeds' verdicts.
//
// After each feed that posted to Discord, the pass is checkpointed before the
// next feed is waited for, or the fetches left running are after a rate limit. The other fetches can take a while and can exhaust the
// pod's memory; without the checkpoint, a pod killed during one would forget
// what it had posted and post it again after restarting. The last feed handled
// needs none, since the caller settles the group straight after.
func reconcilePass(ctx context.Context, p groupPass) (attemptVerdict, feedPlan) {
	began := time.Now()
	plan := planFeeds(p.group, p.cadence, p.now, p.force)
	remaining := len(plan.active)

	var verdict attemptVerdict
	// The run is built per feed so that nothing keeps a handled feed's entries
	// alive while the next one is waited for.
	process := func(feed v1beta1.FeedSpec, fetched fetchOutcome, sender MessageSender) {
		verdict = verdict.fold(processFeed(ctx, feedRun{
			group: p.group, feed: feed, fetched: fetched,
			sender: sender, cadence: p.cadence, recorder: p.recorder, now: p.now,
		}))
	}
	// A pass cut short by a rate limit handles no more feeds, but still records
	// the ones already answered with a wait (Retry-After): the next pass would
	// otherwise fetch them again before it is over.
	abandoned := func(feed v1beta1.FeedSpec, fetched fetchOutcome) {
		if requestedWait(fetched.err) > 0 {
			process(feed, fetched, p.sender)
		}
	}
	for feed, fetched := range fetchAsCompleted(ctx, p.fetcher, p.group, plan.active, abandoned) {
		sender := &postRecorder{MessageSender: p.sender}
		process(feed, fetched, sender)
		remaining--
		if sender.posted && remaining > 0 {
			p.saveProgress(ctx)
		}
		// All feeds in a group share one webhook, so once any feed hits
		// Discord's per-webhook rate limit, processing the rest would only
		// fire more sends that 429 too. Stop here and let the requeue (which
		// backs off for verdict.retryAfter) retry the remaining feeds.
		if verdict.retryAfter > 0 {
			break
		}
	}
	plan.advance(time.Since(began))
	plan.wakeForWaits(p.group, began, time.Now())
	return verdict, plan
}

// saveProgress runs the pass's checkpoint, if it has one.
func (p groupPass) saveProgress(ctx context.Context) {
	if p.checkpoint != nil {
		p.checkpoint(ctx)
	}
}

// postRecorder is a MessageSender that notes whether Discord accepted any
// message sent through it.
type postRecorder struct {
	MessageSender
	posted bool
}

func (s *postRecorder) SendMessage(ctx context.Context, msg discord.Message) error {
	err := s.MessageSender.SendMessage(ctx, msg)
	if err == nil {
		s.posted = true
	}
	return err
}

// feedRun is everything processFeed needs to handle one feed's completed fetch
// in one reconcile, so a caller (Reconcile, or a test) builds one value instead
// of passing a reconciler and a string of positional arguments.
type feedRun struct {
	group *v1beta1.FeedGroup
	feed  v1beta1.FeedSpec
	// fetched is the feed's fetch: the result and the error FetchEntries
	// returned for it.
	fetched fetchOutcome
	// sender delivers the feed's messages to the group's webhook.
	sender MessageSender
	// cadence is the group's resolved timing (cadenceOf), computed once per
	// reconcile.
	cadence cadence
	// recorder receives the Warning Events; nil drops them.
	recorder events.EventRecorder
	// now is the reconcile's clock reading; status timestamps are formatted
	// from it where they are written.
	now time.Time
	// clock reads the time a failure or success is recorded at, for the
	// permanent-failure backoff deadline and the success gauge: those must
	// count from when the attempt happened, not from the reconcile's start, or
	// a slow fetch or a rate-limit wait would eat into the backoff. nil is
	// time.Now; tests pin it (withNow) so their assertions are exact.
	clock func() time.Time
}

// processFeed handles a completed fetch for a single feed: it records the
// fetch outcome, sends new entries that pass the filter, and updates the feed's
// FeedStatus. Fetch, configuration, rendering, and delivery errors are recorded
// in status by the feed's feedAttempt, which also decides whether the failure is
// worth retrying. The whole sequence -- its order, what is settled and the
// syncVerdict it ends with -- belongs to the feedSync opened below and run by
// feedSync.apply. The returned verdict says whether the reconcile should retry
// sooner than the normal interval and, if Discord rate limited the webhook, how
// long to wait before the next attempt.
//
// A panic while the sync is applied is not settled normally, but it is not
// left to discard the feed's progress either: entries already posted to
// Discord would be posted again on the next reconcile, and again on every
// retry if the panic is deterministic. processFeed secures the feed's status
// (feedSync.secureAfterPanic: restored to how it was when nothing was handled
// yet, settled as pending once something was) and re-raises the panic as a
// *feedPanic, which Reconcile recovers to write the group's status before
// failing the reconcile.
func processFeed(ctx context.Context, run feedRun) attemptVerdict {
	fs := feedStatusFor(run.group, run.feed.Name)
	before := fs.DeepCopy()
	syncer := openFeedSync(fs, run.fetched.result, feedSyncSpecFor(run.group, run.now))
	attempt := run.newAttempt(fs)
	defer func() {
		if p := recover(); p != nil {
			syncer.secureAfterPanic(before, attempt, errDeliveryPanicked)
			panic(&feedPanic{url: run.feed.URL, value: p, stack: debug.Stack()})
		}
	}()
	return syncer.apply(ctx, run, attempt)
}

// errDeliveryPanicked is the failure recorded for a feed whose delivery a
// panic interrupted after it had handled an entry (see
// feedSync.secureAfterPanic), so the feed reads as failing and is retried on
// the reconcile's error backoff rather than its next poll. It is recorded as
// is, never wrapping the panic value: LastError, the Delivered condition and
// Events are persisted and widely readable, and a panic value is arbitrary
// (it may quote a payload, a URL or a dependency's internals). The value and
// stack go only to the reconcile error, which is logged (feedPanic.Error).
var errDeliveryPanicked = errors.New("delivery interrupted by a panic")

// feedPanic is a panic raised while processFeed applied one feed's fetch,
// re-raised once that feed's status was secured (see processFeed). It is the
// only panic Reconcile recovers: any other one may have left the status
// half-written, so it propagates unchanged and nothing is written.
type feedPanic struct {
	url   string
	value any
	stack []byte
}

// Error is the diagnostic for the reconcile error, which controller-runtime
// logs: the panic's detail and its stack. It is never persisted; see summary.
func (p *feedPanic) Error() string {
	return fmt.Sprintf("panic while processing feed %s: %s\n%s", p.url, p.detail(), p.stack)
}

// detail describes the panic value for the log without its content, unless
// the Go runtime wrote it. A runtime error's message (an out-of-range index,
// a nil dereference, a failed type assertion) comes from the runtime and names
// only types and indices. Any other value is arbitrary -- a panic(err) can
// carry a webhook URL with its token, which the Discord client otherwise
// never lets into an error (redactURLError) -- so only its type is logged.
// The stack, which says where the panic happened, holds no string contents.
func (p *feedPanic) detail() string {
	if rerr, ok := p.value.(goruntime.Error); ok {
		return rerr.Error()
	}
	return fmt.Sprintf("a %T value (withheld)", p.value)
}

// summary is the stable description persisted in the Ready condition: the
// feed and the panic's class (a Go runtime error or any other panic), never
// the panic value, which is arbitrary and may carry data that must not land in
// a status every reader of the FeedGroup can see.
func (p *feedPanic) summary() string {
	class := "a panic"
	if _, ok := p.value.(goruntime.Error); ok {
		class = "a runtime error"
	}
	return fmt.Sprintf("%s interrupted processing feed %s; see the controller log for the details", class, p.url)
}

// containedPass is reconcilePass with a *feedPanic recovered and returned
// rather than propagated, so Reconcile can still write the group's status
// (the feeds processed before it, and the panicking feed as secured).
func containedPass(ctx context.Context, p groupPass) (verdict attemptVerdict, plan feedPlan, panicked *feedPanic) {
	defer func() {
		if v := recover(); v != nil {
			fp, ok := v.(*feedPanic)
			if !ok {
				panic(v)
			}
			panicked = fp
		}
	}()
	verdict, plan = reconcilePass(ctx, p)
	return verdict, plan, nil
}

// withDefaults fills a nil RSSClient and DiscordClientBuilder with the real
// clients, once per reconciler (SetupWithManager calls it; a reconciler built
// as a literal gets it on its first reconcile). The RSS client deliberately
// uses the controller's unwrapped constructor; production transport wrapping
// belongs to cmd/main.go.
func (r *FeedGroupReconciler) withDefaults() {
	r.defaultsOnce.Do(func() {
		if r.RSSClient == nil {
			r.RSSClient = rss.NewClient(nil)
		}
		if r.DiscordClientBuilder == nil {
			r.DiscordClientBuilder = NewDiscordClientBuilder(nil, nil)
		}
	})
}

// clientsFor returns the feed fetcher and message sender for one reconcile,
// wrapped in the timing adapters, which are the only place feedRequestDuration
// is observed -- not the fetch goroutines or entryDelivery.
func (r *FeedGroupReconciler) clientsFor(feedGroup *v1beta1.FeedGroup, webhookURL string) (FeedFetcher, MessageSender) {
	r.withDefaults()
	return newTimedFetcher(r.RSSClient, feedGroup.Namespace, feedGroup.Name),
		newTimedSender(r.DiscordClientBuilder(webhookURL), feedGroup.Namespace, feedGroup.Name)
}

// fetchOutcome is one feed's fetch: the result and the error FetchEntries
// returned for it.
type fetchOutcome struct {
	result rss.FetchResult
	err    error
}

// fetchAsCompleted fetches feeds concurrently and yields each one with its
// outcome, in the order the fetches finish. The caller handles a feed before
// asking for the next, and at most maxConcurrentFetches feeds are being fetched,
// waiting to be yielded or being handled at any time: handling a feed is what
// makes room to start another. That bounds both the outbound connections and the
// memory a group takes -- a feed's entries can run to several MB, and holding
// all 50 feeds' at once would exceed the default memory limit.
//
// Yielding in the order of feeds instead would let one slow feed hold up every
// feed behind it, so a few unresponsive servers would each cost the pass a full
// fetch timeout, one after the other.
//
// If the caller stops early or panics, the fetches still running are cancelled,
// and waited for, before fetchAsCompleted returns. After an early stop, abandoned
// is then called, on the caller's goroutine, with each outcome that was not
// yielded, the cancelled fetches' errors included.
//
// The FeedGroup's status is only read here (each feed's cache validators), and
// only on the caller's goroutine, never from the fetches. The caller may
// therefore write it while handling a feed.
func fetchAsCompleted(ctx context.Context, f FeedFetcher, feedGroup *v1beta1.FeedGroup, feeds []v1beta1.FeedSpec, abandoned func(v1beta1.FeedSpec, fetchOutcome)) iter.Seq2[v1beta1.FeedSpec, fetchOutcome] {
	return func(yield func(v1beta1.FeedSpec, fetchOutcome) bool) {
		ctx, cancel := context.WithCancel(ctx)
		// Room for every fetch that can be outstanding, so one nobody waits for
		// any more can still finish.
		running := runningFetches{done: make(chan completedFetch, maxConcurrentFetches)}
		defer running.wg.Wait()
		defer cancel()

		started := 0
		for handled := range feeds {
			for ; started < min(handled+maxConcurrentFetches, len(feeds)); started++ {
				running.start(ctx, f, feedGroup, feeds[started])
			}
			next := <-running.done
			if !yield(next.feed, next.outcome) {
				cancel()
				running.drain(abandoned)
				return
			}
		}
	}
}

// completedFetch is a finished fetch and the feed it was for.
type completedFetch struct {
	feed    v1beta1.FeedSpec
	outcome fetchOutcome
}

// runningFetches are the fetches fetchAsCompleted has started; each one's
// outcome goes to done.
type runningFetches struct {
	wg   sync.WaitGroup
	done chan completedFetch
}

// start fetches feed in the background, with the validators its status holds now.
func (r *runningFetches) start(ctx context.Context, f FeedFetcher, feedGroup *v1beta1.FeedGroup, feed v1beta1.FeedSpec) {
	fs := feedStatusFor(feedGroup, feed.Name)
	validators := rss.CacheValidators{
		ETag:         fs.ETag,
		LastModified: fs.LastModified,
	}
	r.wg.Go(func() {
		result, err := f.FetchEntries(ctx, feed.URL, validators)
		r.done <- completedFetch{feed: feed, outcome: fetchOutcome{result: result, err: err}}
	})
}

// drain waits for every started fetch and calls each with the outcomes nobody
// received. No fetch may be started after it.
func (r *runningFetches) drain(each func(v1beta1.FeedSpec, fetchOutcome)) {
	r.wg.Wait()
	close(r.done)
	for left := range r.done {
		each(left.feed, left.outcome)
	}
}

// SetupWithManager sets up the controller with the Manager.
func (r *FeedGroupReconciler) SetupWithManager(mgr ctrl.Manager) error {
	r.withDefaults()
	if r.Recorder == nil {
		r.Recorder = mgr.GetEventRecorder("feedgroup-controller")
	}
	if r.WatchWebhookSecrets {
		// Looked up by feedGroupsForSecret on every Secret event.
		if err := mgr.GetFieldIndexer().IndexField(context.Background(), &v1beta1.FeedGroup{},
			webhookSecretNameField, indexWebhookSecretName); err != nil {
			return err
		}
	}
	b := ctrl.NewControllerManagedBy(mgr).
		// Status is written by this controller, so reacting to those writes
		// would re-enqueue every reconcile that changed anything (and, for a
		// failing feed whose RetryCount ticks up each pass, loop at
		// API-round-trip speed instead of RetryInterval). Only spec changes
		// (generation bumps), creates and deletes matter; periodic work is
		// driven by RequeueAfter.
		For(&v1beta1.FeedGroup{}, builder.WithPredicates(predicate.GenerationChangedPredicate{}))
	if r.WatchWebhookSecrets {
		// A replaced webhook Secret lets a feed backed off after a permanent
		// send failure retry right away (see noteWebhookSecretVersion).
		// Metadata only: the informer never holds Secret data, and the
		// webhook URL itself is still read uncached in webhook.
		b = b.Watches(&corev1.Secret{}, handler.EnqueueRequestsFromMapFunc(r.feedGroupsForSecret),
			builder.OnlyMetadata, builder.WithPredicates(predicate.ResourceVersionChangedPredicate{}))
	}
	return b.
		Named("feedgroup").
		WithOptions(controller.Options{
			MaxConcurrentReconciles: r.MaxConcurrentReconciles,
			// controller-runtime v0.24 already defaults UsePriorityQueue to
			// true, but the queue is dominated by periodic RequeueAfter
			// items (every FeedGroup's interval/retry-interval), so pinning
			// this explicitly documents that fresh spec-change events are
			// meant to jump ahead of that backlog rather than wait behind
			// hundreds of routine retries -- and keeps that guarantee if the
			// upstream default ever changes.
			UsePriorityQueue: new(true),
		}).
		Complete(r)
}
