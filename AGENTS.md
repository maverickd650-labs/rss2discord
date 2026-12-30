# rss2discord-operator

A Kubernetes operator (Go, kubebuilder, controller-runtime) that polls the RSS/Atom feeds listed in
`FeedGroup` resources (`rss2discord.maverickd650.dev/v1beta1`, the only kind) and posts new entries to
Discord through incoming webhooks.

Each reconcile fetches a group's feeds, filters and renders the new entries, sends them, and records
per-feed delivery state in `FeedGroup.Status`.

| Path | What it does |
| --- | --- |
| `internal/rss` | Fetches and parses feeds, behind the SSRF-guarded HTTP client |
| `internal/discord` | Builds and sends webhook messages: host allowlist, length limits, rate limits |
| `internal/msgtemplate` | Sandbox for user-written message templates |
| `internal/controller` | The reconciler: planning, delivery, retries, status, metrics |
| `dist/chart` | The Helm chart, partly generated and partly hand-tuned |

`docs/glossary.md` defines the names used in `internal/controller`. Read it before changing delivery,
retry or status code.

## Commands

Run tasks with `mise run <task>`, never `golangci-lint` or a whole-suite `go test` directly: the tasks
run codegen, fetch the envtest binaries and use a custom lint binary. CI runs the same tasks.
`.mise/config.toml` lists them all. Run one task per command: mise passes any later words to the first
task as arguments.

- `mise run test`: codegen, `fmt`, `vet`, then all tests except e2e
- `mise run lint-fix`: lint, applying fixes
- `mise run manifests`: regenerate CRDs and RBAC
- `mise run generate`: regenerate deepcopy and apply configurations
- `mise run helm-chart-refresh`: regenerate `dist/chart` from `config/`
- `mise run test-e2e`: e2e tests. They delete resources freely, so only run them against their own Kind
  cluster (`rss2discord-operator-test-e2e`, created if missing), never a shared or real one.

To run one test, regenerate first if types or markers changed, then:

```bash
go test ./internal/controller/ -run TestName -v
go test ./internal/controller/ -run TestControllers -args -ginkgo.focus="substring"
```

## Before you finish

- After changing any `*.go` file, run `mise run lint-fix` and `mise run test`.
- After changing `*_types.go` or a `+kubebuilder` marker, first run `mise run manifests` and
  `mise run generate`, and commit the generated files.
- After changing CRDs, RBAC or `config/manager`, also run `mise run helm-chart-refresh`.

## Do not edit by hand

- Generated files: `config/crd/bases/*.yaml`, `config/rbac/role.yaml`, `**/zz_generated.*.go`,
  `api/*/applyconfiguration/**`, `dist/install.yaml`, `CHANGELOG.md` and `PROJECT`.
- `// +kubebuilder:scaffold:*` comments: kubebuilder inserts code at them, so never delete or move them.
- New APIs and webhooks: scaffold them with `kubebuilder create api` or `kubebuilder create webhook`, and
  keep files where kubebuilder puts them.

## Security

Feed URLs, feed content, webhook secrets and message templates all come from users. Never weaken,
bypass or duplicate these guards, not even for a test:

- Feed fetches go through the guarded client in `internal/rss/transport.go`, which refuses non-public IPs.
- Webhook posts go only to HTTPS hosts in `AllowedWebhookHosts` or the operator's `--extra-webhook-hosts`.
- Webhook URLs and tokens never appear in errors, logs, Events, metrics or status.
- User templates are parsed and run only by `internal/msgtemplate`.

## Rules by area

Read the matching file before changing code in that area.

| Changing | Read |
| --- | --- |
| `internal/rss`, `internal/discord`, `internal/telemetry`, `cmd` | `.claude/rules/outbound-http.md` |
| `internal/controller`, `internal/msgtemplate` | `.claude/rules/controller.md` |
| `api`, `config/crd` | `.claude/rules/api-types.md` |
| `dist/chart`, `config`, `test/chart`, `test/promrules` | `.claude/rules/chart-and-manifests.md` |
| `.github/workflows`, `.github/actions`, `.mise` | `.claude/rules/ci.md` |
| Any `*_test.go` | `.claude/rules/tests.md` |

## Commits and pull requests

- Use Conventional Commits (`feat:`, `fix:`, `chore:`; `!` for a breaking change). release-please builds
  versions and the changelog from them.
- Never write `owner/repo#123` for another repository in a commit message, pull request or comment.
  GitHub links it and notifies that repository's maintainers. Use the full URL, or `owner/repo issue 123`.
