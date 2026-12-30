---
paths:
  - "internal/controller/**"
  - "internal/msgtemplate/**"
---

# Controller invariants

`docs/glossary.md` explains the types named here, and their doc comments give the full reasoning.

## Structure

- `processFeed` depends on the `FeedFetcher` and `MessageSender` ports (`ports.go`), not concrete clients
  or the reconciler. `reconcilePass` does no Kubernetes I/O apart from saving progress through
  `groupSync.checkpoint`.
- At most `maxConcurrentFetches` feeds' entries are in memory at once: handling a feed is what lets another
  fetch start. Feeds are handled in the order their fetches finish, not spec order.

## Delivery

- `feedSync.apply` owns the order of the steps. The config check comes before `begin`, because a config
  error must leave the status untouched.
- `feedSync.close` is the only code that settles a fetch: `Initialized`, the ETag and Last-Modified
  validators, clearing a failure, and pruning `LastSent`.
- The send loop stops at the first unresolved entry, so the watermark never passes an entry that wasn't
  sent. Future-dated entries never become the watermark.
- `ledger.go` alone owns the `LastSent` keys, the watermark and the uniqueness rules. Changing entry identity
  or keys needs a lossless migration of existing status, or feeds get re-posted.
- `catchUpLimitOf` is the only reader of `Spec.CatchUpLimit`, and `cadenceOf` the only parser of
  `Interval`, `RetryInterval` and `Retries`.
- A panic in one feed is recovered as a `*feedPanic`, so entries already posted stay recorded. Its value
  must never reach status, conditions or Events, and `ObservedGeneration` must not advance.

## Failures, retries and metrics

- Every outcome goes through `feedAttempt.record` (`attempt.go`). Nothing else increments
  `feedOperationsTotal`, sets `Reachable` or `Delivered`, decides a retry or emits the failure Events.
  Callers pass the error and never classify it.
- `RetryCount`, `BackoffUntil` and `Rejection` are touched only through `retryState` and `retryRun`
  (`backoff.go`). Use `retryStateOf` unless you need the phase, and don't keep a `retryRun` past the one
  transition it was created for.
- Persistent-failure Events fire once: when `RetryCount` equals the limit (`==`, not `>=`), or when a
  permanent failure's backoff first reaches its cap.
- Each attempt records exactly one `outcome` label. `outcomeFetchError` and `outcomeSendError` are prefixes,
  never recorded raw. A new outcome or `failureClass` also needs a Grafana dashboard panel and
  usually an alert (`TestObservabilityContract`). `render_error` has no alert on purpose.
- `feedRequestDuration` is observed only by the timing adapters in `ports.go`.
- Condition and Event reasons are user-visible API. Declare each as a const in `conditions.go` or
  `classify.go` (`TestProductionReasonsAreNamedConstants`).

## Status

- Per-feed state goes on `FeedStatus` in `Status.Feeds`, matched by feed name, never in a parallel map.
- `applyStatus` is the only status writer. It uses server-side apply and a context detached from
  cancellation, so a shutdown can't lose the record of posted entries.
- One string the API server rejects fails the whole group's write, and the group's feeds are then re-posted
  on every retry. Pass anything a feed or server controls through `clampText`, `clampWatermark` or
  `storableValidator` first.

## Webhook Secret

- Read the webhook URL uncached. The optional Secret watch is metadata-only.
- Don't add `list` or `watch` on Secrets to the `+kubebuilder:rbac` markers. The chart grants them only for
  namespace-scoped installs or an explicit opt-in.

## Rendering

- Sanitize entry fields once, in `displayOf`. Embeds and templates read the `displayEntry`, never raw
  entry fields.
- `internal/msgtemplate` is the only production package that may import `text/template`
  (`TestOnlyTheSandboxImportsTextTemplate`). Keep template output bounded: no `range`, `define`,
  `template`, `with`, assignment or string-building builtins.

## Logging

- Use structured `logf` calls with balanced key-value pairs. Messages in this package start in lower case
  and have no final period.
