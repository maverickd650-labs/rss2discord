---
paths:
  - "internal/rss/**"
  - "internal/discord/**"
  - "internal/telemetry/**"
  - "cmd/**"
---

# Outbound HTTP and parsing

## Feed fetches (`internal/rss`)

- `newDefaultHTTPClient` (`transport.go`) resolves the host and rejects every IP that `isPublicIP` does
  not allow. Redirects and repeated DNS lookups must dial through it too.
- Production code calls `rss.NewClient(nil)`. Only `cmd/` may use `NewClientWithTransportWrap`, which wraps
  the guarded transport. `TestProductionCallersKeepTheSSRFGuard` fails on any other `http.Client`,
  `http.Transport` or `http.Get`.
- Keep the http/https scheme check and the response-size cap in `client.go`.
- A feed may be hostile and 10 MiB long. Bound every slice and string that parsing accumulates, as
  `maxFeedEntries`, `maxCategories` and `maxNSCandidates` do.
- `parseBody` decodes while downloading but always reads the body to the end, so a size-cap or network
  failure wins over the parse result.
- Atom 1.0 identity, link and date elements are matched by namespace (`atomEntry`), so an extension's
  `<ext:id>` can't replace them. Other documents are matched by local name (`looseAtomEntry`).
- Return typed errors (`ParseError`, `ResponseTooLargeError`, `InvalidURLError`). `classifyFetchError` in
  the controller matches on them, never on `encoding/xml` types.

## Webhook posts (`internal/discord`)

- `prepareRequest` does all validation and touches neither the network nor the rate limiter. `exchange`
  does the I/O. Keep the split, so a rejected host never reaches either.
- `ExtraHosts` come only from the operator's flags, never from a FeedGroup or Secret.
- Strip every `*url.Error` through `redactURLError`, pass text the server chose through `redactTarget`, and
  never use its reason phrase.
- `allowed_mentions.parse` stays empty. Only configured role and user IDs may ping, so feed text never can.
- All of Discord's length limits live in `Fit` (`fit.go`). Add new ones there, and keep it idempotent.
- Unsafe links (`javascript:`, `data:`) are stripped in `internal/controller/sanitize.go`, not here.
