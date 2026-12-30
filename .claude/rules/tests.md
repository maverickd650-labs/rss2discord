---
paths:
  - "**/*_test.go"
---

# Tests

- Write ordinary `testing` tests. Use Ginkgo only in the envtest suite of `internal/controller`
  (`suite_test.go`) and in `test/e2e`.
- To test one feed's handling, build a `feedRun` with `testRun(t, ...)` and script responses with the fakes
  in `ports_test.go`. Use a mock server when the real clients' error mapping matters.
- A test that calls `processFeed` directly and checks `feedRequestDuration` must wrap its client in
  `newTimedSender`.
- Reach a local feed server through `testRSSClient()`, or the `srv.Client()` of an in-memory
  `httptest.NewTestServer`.
- Address a mock Discord server by a real `https://discord.com/...` URL through its in-memory client. Never
  write to `discord.AllowedWebhookHosts`.
- Tests of the SSRF guards must use real loopback servers, because the in-memory client skips the dialer.
- `goconst` is enabled, so move repeated string literals into constants.
