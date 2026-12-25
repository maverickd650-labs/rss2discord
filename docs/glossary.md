# Glossary

Terms used in `internal/controller` (and `internal/msgtemplate`), with the names the code gives them.

**Feed sync** (`feedSync`, `feed_sync.go`)
: The application of one fetch of one feed to that feed's `FeedStatus`. It is opened
  with `openFeedSync` and run by one method, `apply`, which does the whole sequence
  (record the fetch outcome, the config check that must precede `begin`, `begin`, the
  send loop), derives the `syncVerdict` from how far it got and closes exactly once as its
  last act. It owns the order in which a fetch is applied (title stamping, sort, delivery
  ledger construction over the untrimmed fetch,
  watermark lookup, delivery plan,
  catch-up limit, backlog skip) and is the only place that settles the status. It hands
  the send loop the entries to consider (`entries`), the render-failure evidence window
  (`renderEvidence`) and three ledger operations (`sent`, `markHandled`, `identity`).

**FeedStatus settlement** (`feedSync.close`)
: Deciding, from how a sync ended, what the status may now claim: `Initialized`, the
  stored ETag/Last-Modified validators, a cleared failure
  (`LastError`, `RetryCount`, the feed backoff) and `LastSent` pruning. A fetch is
  *accounted for* when every entry from it was sent, filtered out, already sent or
  skipped; only then are validators stored, because a conditional GET that comes back 304
  would otherwise strand an unsent entry.

**Sync verdict** (`syncVerdict`)
: How a sync ended: `syncFetchFailed`, `syncNotModified`, `syncEmpty`, `syncConfigError`,
  `syncPending` (some entry is still unresolved, even if its retries are exhausted) or
  `syncAccountedFor`.

**Catch-up** (`catchUpLimit`, `limitCatchUp`, `defaultCatchUpLimit`; all in `delivery_plan.go`)
: How much of a feed's existing entries are delivered when there is no usable watermark:
  the newest `catchUpLimit` of them, falling back to `defaultCatchUpLimit` (5) for a
  non-positive limit. An explicit limit of 0 on a true first sync skips the backlog
  instead (`BacklogSkipped`): the newest entry becomes the watermark and nothing is sent.
  `catchUpLimitOf` resolves the spec once; `planDelivery` decides, and the resulting
  `deliveryPlan` exposes the window as `entries` (to send) and `renderEvidence`.

**Delivery ledger** (`deliveryLedger`, `ledger.go`)
: A feed's delivery bookkeeping over one fetch, and the single identity index of it: the
  `LastSeenEntry` watermark and the `LastSent` dedup keys, the whole sorted fetch, one
  `identityRecord` per entry (identity, watermark form, entry key, stripped identity, the
  stripped identity when unique, and the keys that record it) and every uniqueness count those
  rules need (`claims`), all computed once at construction. `feedSync.begin` builds it once per fetch, after the sort and before
  any catch-up trim, over the whole untrimmed fetch, so an entry's stripped identity is only
  unique if it is across the feed, however the entries are later trimmed. It alone writes the watermark and `LastSent` (apart from
  status normalization and pruning) and owns the key scheme -- an entry's own key
  (`hashIdentity(identity)`) plus, when its stripped link identity is unique in the fetch, the
  stripped key (`strippedKey`). Delivery uses `sent`, `markHandled` and `identity`, so every
  "is this identity unique" rule is decided in `ledger.go`.

**Watermark** (`FeedStatus.LastSeenEntry`)
: The identity of the last entry handled; a later scan resumes just past it. An identity the
  status can't store (too long, or with a control character the API server rejects) is kept as
  a digest (`clampWatermark`).

**Future-dated entry** (`deliveryLedger.setFutureAside`, `future_entries.go`)
: An entry dated more than `futureDatedAfter` (24h) past the reconcile, usually a typo. It is
  delivered like any other but set aside: it never becomes the watermark, where it would hide
  everything published before its date, and only its `LastSent` keys, which are never pruned
  while it is set aside, say it was sent. It stays aside once its date has come, as long as
  `LastSent` has room for the keys of every entry set aside (`keepSentAside`). With more than `maxFutureDated` (10) of them in a
  fetch, or nothing else in it, the feed is read by date alone.

**Watermark lookup** (`watermarkLookup`, `deliveryLedger.resume`, `ledger.go`)
: Where a feed's watermark stands against the ledger's fetch, as one value: `watermarkNone` (no
  watermark stored), `watermarkFound` (it stands for the entry at `index`, matched by
  identity or by unique stripped identity) or `watermarkLost` (stored, but no entry of the
  fetch it stands for). `planDelivery` decides from it: found resumes past the entry; lost
  falls through to the catch-up cap, unlike none, which may skip the backlog.

**Reconcile pass** (`reconcilePass`, `feedgroup_controller.go`)
: The pure middle of a reconcile, once the webhook is resolved: plan the due feeds, fetch them
  concurrently and fold each through `processFeed`, stopping after a Discord rate limit. It does
  no Kubernetes I/O and returns the folded `attemptVerdict` and the `feedPlan`. `openGroupSync`
  opens the group's status lifecycle before it; `groupSync.settlePass` is the settlement after it.

**Group sync** (`groupSync`, `settle.go`)
: The application of one reconcile's outcome to that `FeedGroup`'s `FeedGroupStatus`. It is
  opened with `openGroupSync` (normalizing `Status.Feeds` to `Spec.Feeds`, forgetting metric
  series for pruned feeds, resetting permanent backoffs on a spec change, snapshotting
  pre-reconcile status to skip no-op API writes, and resolving the group's `cadence`) and settled
  through explicit methods: `settlePass` (advancing `ObservedGeneration` and requeuing from the
  plan and verdict), `settleWebhookError` (advancing `ObservedGeneration` and surfacing the error
  on `Ready`), or `settlePanic` (preserving `ObservedGeneration` and surfacing the panic on
  `Ready`). It summarizes `Ready` and `FeedReachable` conditions (gating `InvalidInterval` Warning
  Events via `setSemanticCondition` / `setReadyCondition` in `status_store.go`), refreshes per-feed
  gauges, and writes status via server-side apply when changed.

**Group cadence** (`cadence`, `cadence.go`)
: A FeedGroup's timing resolved once from its spec by `cadenceOf`: `poll` (`Spec.Interval`),
  `retry` (`Spec.RetryInterval`, also the permanent-failure backoff base) and `maxRetries`
  (`Spec.Retries`, at least 1). Parsed durations are floored at `minParsedInterval`; blank
  or unparsable ones take `fallbackInterval`/`fallbackRetryInterval`. `err` carries the
  first unparsable field (interval before retryInterval) for the Ready condition's
  `InvalidInterval`. `planFeeds`, `requeueDecision`, `feedAttempt` and `summarizeGroup` all
  read it; none parses those spec fields itself.

**Feed run** (`feedRun`, `feedgroup_controller.go`)
: Everything one feed's handling in one reconcile needs, as one value: the group, the feed's
  spec, its `fetchOutcome`, the `MessageSender`, the group's `cadence`, the Event recorder (nil
  drops Events), the reconcile's timestamp (for `LastChecked` and handled entries) and a clock read when an outcome is recorded (the permanent-failure backoff deadline and the success gauge; nil is `time.Now`). `newAttempt` opens the `feedAttempt` from it.

**Feed attempt** (`feedAttempt`, `attempt.go`)
: The outcomes of processing one feed in one reconcile -- a fetch succeeding or failing,
  an entry failing to render, failing to send, being rate limited, sent or skipped, a
  skipped backlog, a config error -- each applied through the single entry point
  `record(outcome, err)`, which classifies the error itself (a fetch failure by
  `classifyFetchError`, a send failure by `classifySendError`, a `*discord.RateLimitError`
  becoming the rate-limited outcome), so callers only report what went wrong. It owns the outcome metric label, the `Reachable` /
  `Delivered` condition, `LastError`, `RetryCount`, permanent backoff, the once-only
  persistent-failure Events and the retry decision. Config-error Events use semantic changes to
  the `Delivered` condition (`Status`, `Reason` or `Message` via `setSemanticCondition` /
  `setFeedCondition` in `status_store.go`), not `ObservedGeneration`-only updates;
  `summarizeGroup` (`group_summary.go`) uses the same helper via `setReadyCondition` to gate
  `InvalidInterval` Warning Events on `Ready`.

**Retry run** (`RetryCount`, `BackoffUntil`, `Rejection`)
: The consecutive failures of one phase of a feed's sync -- fetch (`Reachable` False) or
  delivery, meaning render and send (`Reachable` True, `Delivered` False). A run belongs to
  its phase: a successful fetch ends a fetch-phase run (`RetryCount` and the backoff reset)
  but not a delivery run, and a fetch failure ends a delivery run before starting its own.
  `retryState` and `retryRun` (both in `backoff.go`) are the only code that touches
  these fields. The rejection count is per entry (it starts over when Discord rejects a
  different one) and is cleared with the run. `retryStateOf(fs)` provides the phase-independent view
  for counting, scheduling, backoff and clearing. `runOf(fs)` embeds that state and captures
  the current phase from `Reachable` for phase-sensitive transitions. One `retryPhase` type
  represents fetch, delivery or unknown; an absent `Reachable` condition stays unknown.
  `fetchSucceeded`, `fail` and `sendCaused` use the phase captured by the same `retryRun`
  rather than re-reading the mutable condition. A `retryRun` is short-lived: create it for
  one phase-sensitive transition and do not retain it across independent calls or reconciles.
  The phase of a failure is a separate `failurePhase` type with only fetch and delivery
  values, so the existing-run `phaseUnknown` cannot be passed to `fail`.

**Webhook Secret resolution** (`FeedGroupReconciler.webhook`, `secret_watch.go`)
: Reading the group's webhook Secret without caching its data, validating the configured key
  and non-blank URL, and recording the Secret's resourceVersion. Keeping this beside
  `feedGroupsForSecret`, `noteWebhookSecretVersion` and `clearSendBackoffs` puts Secret
  resolution and change handling in one module.

**Discord client builder** (`NewDiscordClientBuilder`, `ports.go`)
: The shared constructor for Discord message senders. One builder owns one pooled HTTP client
  and one rate limiter, and every sender it creates uses both. A nil HTTP client selects
  `discord.NewHTTPClient()`; production supplies the transport-wrapped client from
  `cmd/main.go`, while controller defaults and test harnesses use the same builder.

**Feed check** (`feedCheck`, `check.go`)
: A view over a `FeedStatus` of its last check, in the style of `retryState`: `failed` (an error is
  in status; what Ready's `FeedErrors` count and the `feed_healthy` gauge mean), `failedOrRetrying`
  (the scheduler's wider notion, which also counts a retry run still in progress), and the parsed
  `lastChecked` / `untilDue` that `feedDue` and `planFeeds` share.

**Entry delivery** (`entryDelivery`, `delivery.go`)
: The per-entry send loop of one feed's sync. `run` scans the entries the feed sync hands it,
  skipping those already sent or filtered out, rendering and sending the rest, and recording
  each outcome with the feed attempt. It owns when the scan ends -- the first render, send or
  rate-limit failure stops it, so the watermark never moves past an unresolved entry -- and
  the render-failure policy (`renderFailed`): an entry that still fails to render after its
  retries are exhausted is skipped (marked handled, recorded as skipped) only if another entry
  of the window renders (`entryDelivery.otherEntryRenders`, which owns that scan: the window counts
  entries before the watermark and already sent ones, but not filtered-out ones -- which would
  never be delivered, so prove nothing -- nor those the catch-up trim left out), otherwise the scan holds. It also owns
  the rejection policy (`sendFailed`): once Discord has rejected an entry (HTTP 400)
  `maxRejectedAttempts` times, counted per entry by `retryState.rejected`, `sendPast` posts later entries until
  one is accepted, or until `rejectedProbes` of them were rejected (`maxRejectedProbes` at first, more after each further rejection). Only then is the rejected entry skipped, with any passed on the way that
  failed too; otherwise everything is held. It is the only caller of
  `groupMetrics.overflow`. Its result is an attempt verdict.

**Attempt verdict** (`attemptVerdict`)
: What recording an outcome means for the rest of the reconcile: `retry` (come back after
  `RetryInterval`), `retryAfter` (how long Discord asked the webhook to be left alone) and
  `pending` (an entry is still unresolved, even if its retries are exhausted). `fold`
  combines verdicts across entries and feeds, and `settlement` turns the send loop's
  verdict into the feed sync's close verdict: `pending` closes it `syncPending`,
  otherwise `syncAccountedFor`.

**Permanent failure** (`failureClass.permanent`)
: A failure retrying on the normal schedule won't fix (a 404, bad XML, a deleted webhook).
  It backs off exponentially from its first occurrence, capped at 6h, and never asks for a
  faster retry; one Event announces the first time the backoff reaches the cap. A
  transient failure instead retries until `RetryCount` reaches the retry limit, and one
  Event announces that.

**Feed backoff** (`retryState.extend`, `backoff.go`)
: A feed's permanent-failure backoff, part of its phase-independent retry state (a view over
  its `FeedStatus`, `retryStateOf(fs)`). `extend(base, now)` sets it to `base * 2^RetryCount`
  capped at `maxPermanentBackoff` (6h) and reports `firstCapped`, true only for the failure
  whose backoff first reaches the cap (the caller fires the `BackoffCapped` Event once);
  `active(now)` is what `planFeeds` skips on (a malformed value is not a backoff);
  `deferFor` sets the same field to the wait a feed's server asked for (`Retry-After` on a
  429 or 503, capped at 24h by `internal/rss`); unlike a permanent backoff, that one wakes
  the group when it ends (`feedPlan.wakeForWaits`, `retryRun.serverRequested`).
  `clear()` ends it and zeroes `RetryCount` so the next backoff starts from the bottom.
  `sendCaused()` is phase-sensitive: it uses the phase captured by `runOf(fs)` and does not
  re-read `Reachable` to decide whether the backoff came from a send failure (so a changed
  webhook Secret clears it).

**Display entry** (`displayEntry`, `displayOf`, `display.go`)
: An `rss.Entry` as Discord shows it: title, description, feed title, link, image,
  published (RFC 3339 and Unix), author and comma-separated categories, built once per entry
  by `displayOf`. Both the embed (`feedRenderer.build`) and message templates read from it
  directly and never sanitize raw entry fields themselves, so the per-field rules (`stripHTML`,
  `httpURLOrEmpty`, in `sanitize.go`) are readable in one place. The body is kept raw and
  stripped by the lazy `Content()` method only when a template references `{{.Content}}`.

**Message template sandbox** (`msgtemplate`, `internal/msgtemplate`)
: The only place user-supplied message templates are parsed or run. `Compile` trims,
  falls back when blank, parses with the helper funcs and rejects unbounded constructs
  (`range`, `define`/`template`, `with`, variable assignment, string-building builtins);
  it returns an opaque `Template` whose `Execute` writes through a size-capped buffer and
  returns no partial output on error. No other production package may import
  `text/template` (`TestOnlyTheSandboxImportsTextTemplate`). The controller executes templates
  directly against the sanitized `displayEntry`.
