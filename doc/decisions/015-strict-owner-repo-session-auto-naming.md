# 015. Strict owner/repo session auto-naming

Date: 2026-03-13

## Status

Accepted

## Context

`p` supports creating sessions from a directory path and allows pinning a custom session name via `--name`. A common workflow is creating a session from a GitHub-style path like `owner/repo`, and repeatedly typing `--name owner-repo` is friction.

At the same time, the project values predictable, non-opportunistic behavior (no clever discovery or guessing beyond the explicit user input).

## Decision

When `--name` is omitted and the provided path argument is exactly two clean relative segments (`owner/repo`), infer the default session name as `owner-repo`.

This inference is intentionally strict:

- Only applies to relative paths with exactly one `/` separator.
- Rejects paths starting with `/`, `~`, or `.`.
- Rejects `.` / `..` segments, empty segments, and non-ASCII/unsafe characters (allow only `[A-Za-z0-9._-]`).
- For all other inputs, preserve the existing default (directory basename).

## Consequences

**Positive:**

- Reduces repetition for the common `owner/repo` workflow.
- Keeps naming deterministic and easy to reason about.

**Negative:**

- Some plausible inputs (e.g. `./owner/repo`, `owner/repo/`) do not get the convenience behavior.
- Windows-style paths are explicitly excluded from this inference.

## Alternatives Considered

1. **Always derive names from the entire path** (e.g. `src-owner-repo`). Rejected: too opportunistic and changes long-standing expectations.
2. **Infer for any two segments after normalization** (e.g. trimming `./`). Rejected: increases ambiguity and surprise potential.
3. **Add a dedicated flag** (e.g. `--gh owner/repo`). Rejected: adds surface area for a small convenience.

## Related

- Planning: `doc/.plan/.done/feat-auto-savvyai-pr-invocation/`
- ADR-011: `doc/decisions/011-session-history-ledger.md`
- ADR-002: `doc/decisions/002-zero-config-tmux-execution.md`
