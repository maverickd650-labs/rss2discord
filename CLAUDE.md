@AGENTS.md

## Claude Code

- The files in `.claude/rules/` load by themselves when you open a matching file with Read or Edit. If you
  change files with shell commands instead, read the matching rule first.
- Use the `security-reviewer` subagent on any change to `internal/rss/transport.go`,
  `internal/rss/client.go` or `internal/discord/client.go`.
- Hooks in `.claude/settings.json` block edits to most generated files and run `mise run lint-fix` after each
  edited Go file.
