# 017. Explicit Snapshots for Session Restore

Date: 2026-08-07

## Status

Accepted

## Context

The session history ledger records individual create and attach events for browsing and relaunching work. It can contain stale sessions, repeated entries, and incomplete window state, so replaying it would not reliably reproduce the tmux server at a particular moment.

Restoring after a tmux server restart requires a deliberate, coherent record of the sessions and windows the user wants to recover.

## Decision

Session restore uses an explicit snapshot created by `p --snapshot`, stored separately from the history ledger. The snapshot records the capture time and each session's name, path, and windows.

`p --restore` recreates only sessions that are not already running and whose saved directories still exist. Existing sessions and entries with missing directories are skipped.

## Consequences

- Restore reflects an intentional point-in-time state instead of accumulating stale history.
- Users control snapshot freshness by running `p --snapshot` before shutdown or periodically.
- Missing directories and already-running sessions do not prevent other sessions from being restored.
- Snapshot data adds a separate state file and does not provide continuous or automatic persistence.

## Alternatives Considered

1. Replay the session history ledger. Rejected because it is event-oriented, may be stale, and does not represent a coherent server state.
2. Capture windows on every attach. Rejected because it would make the lightweight history ledger responsible for full restore state.
3. Automatically snapshot every session mutation. Deferred because it expands the feature into continuous state synchronization and introduces more failure modes.

## Related

- Planning: `.plan/.done/feat-session-snapshot-restore/`
- ADR-011: Session history ledger and duplicate attach
- ADR-016: tmux exact-target syntax and session name sanitization
