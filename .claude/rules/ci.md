---
paths:
  - ".github/workflows/**"
  - ".github/actions/**"
  - ".mise/**"
---

# CI and tasks

- Workflows call `mise run <task>`. Put new logic in a task, so it runs the same locally and in CI.
- Pin every action to a full commit SHA, with the version in a comment.
- Set `permissions: {}` at workflow level and grant each job only what it needs.
- Never check out untrusted pull request code under `pull_request_target`.
