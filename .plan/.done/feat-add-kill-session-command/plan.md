# Add Kill Session Command

**Branch:** `feat/add-kill-session-command`
**Status:** Implemented
**Backlog:** 34

## Requirements

- `p --kill` kills the session attached to the current tmux client.
- `p --kill --name <session-name>` kills the explicitly named session.
- Killing is immediate and scriptable; there is no confirmation prompt.
- Bare `p --kill` outside tmux returns a helpful error instead of selecting or guessing a session.
- Named session targets use tmux exact-target syntax from ADR-016.

## Decisions and constraints

- ADR-006 supports this feature because killing sessions is part of `p`'s tmux session-management responsibility.
- ADR-016 requires exact targets in the form `=session:`. User-supplied names are not sanitized because they refer to existing sessions and must match exactly.
- `--kill` has no selector fallback. The selector remains the behavior of bare `p`.
- `--kill` accepts only an optional `--name`/`--name=` argument; paths and unrelated flags are rejected.

## Implementation

1. Extend command parsing, dispatch, usage, and examples with the kill command.
2. Resolve the current tmux session when no name is supplied.
3. Add a tmux execution function that kills an exact session target and returns useful stderr on failure.
4. Add parsing, handler, current-session, and exact-target execution tests.
5. Document both command forms in the README.

## Acceptance criteria

- Named kills invoke `tmux -f /dev/null kill-session -t =<name>:`.
- Bare kills inside tmux resolve `#{session_name}` and kill that exact session.
- Bare kills outside tmux fail without invoking tmux.
- Missing/empty `--name` values and extra arguments fail parsing.
- Existing commands retain their behavior and all quality checks pass.

## Verification

- `make check` passed with `GOCACHE` redirected under `/tmp`.
- `go vet ./...` passed.
- `go test ./...` passed, including fake-tmux checks that inspect arguments without killing real sessions.
- `golangci-lint run --fast --timeout 5m --concurrency 2` passed.
- `git diff --check` passed.
- CodeRabbit structured review completed with zero findings after its earlier duplicate-`--name` finding was fixed and covered by a regression test.

## Deferred

- Interactive session selection for killing.
- Confirmation prompts or a configurable safety mode.

## Related ADRs

- [ADR-006: Simplify to session-only mode](../../../doc/decisions/006-simplify-to-session-only.md)
- [ADR-016: tmux exact-target syntax and session name sanitization](../../../doc/decisions/016-tmux-exact-target-syntax-and-session-name-sanitization.md)
