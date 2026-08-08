# Feature: Session Snapshot & Restore

**Branch:** `feat/session-snapshot-restore`
**Based on:** `spike/session-store-restore-facility`
**Status:** Implemented

## Summary

Added two new commands to save and restore tmux session state:
- `p --snapshot` - Captures all running sessions with windows to `snapshot.json`
- `p --restore` - Restores sessions from the last snapshot

## Changes

### New Commands

| Command | Description |
|---------|-------------|
| `p --snapshot` | Saves current session state (names, paths, windows) |
| `p --restore` | Restores sessions from snapshot (skips already-running) |

### Files Modified

1. **`internal/history/ledger.go`**
   - `Window` struct (index, name, path)
   - `SessionSnapshot`, `Snapshot` types
   - `SaveSnapshot()`, `LoadSnapshot()` functions

2. **`internal/history/ledger_test.go`**
   - `TestSaveAndLoadSnapshot`
   - `TestLoadSnapshotNotFound`

3. **`internal/tmux/session.go`**
   - `ListWindows(sessionName)` function

4. **`internal/tmux/execute.go`**
   - Exported `ConfigureSession()`, `CreateDefaultWindows()`

5. **`main.go`**
   - `--snapshot`, `--restore` command parsing
   - `snapshotCurrentState()`, `restoreFromSnapshot()`, `restoreSessionFromSnapshot()`

6. **`README.md`**
   - Documented new commands in Quick Reference
   - Added "Session Snapshot & Restore" section

## Design Decisions

1. **Snapshot over ledger** - Restore uses explicit snapshot (not ledger history) to avoid restoring stale sessions
2. **No window capture on attach** - Removed from `logLaunch()` to keep ledger lightweight; snapshot is the right tool for full state
3. **Skip existing sessions** - Restore only creates sessions that aren't already running
4. **Skip missing directories** - Gracefully handles deleted project directories

## Testing

```bash
# Take snapshot of current state
p --snapshot

# Kill a session to simulate crash
tmux kill-session -t some-session

# Restore from snapshot
p --restore
```

Automated verification completed during PR preparation:

- `make check` passed with `GOCACHE=/tmp/p-go-build-cache`.
- `golangci-lint run --fast --timeout 5m --concurrency 2` passed.
- `git diff --check` passed.
- CodeRabbit review was attempted but its free CLI allowance was rate-limited; prior review artifacts remain archived with this plan.

## Related ADRs

- [ADR-016: tmux exact-target syntax and session name sanitization](../../../doc/decisions/016-tmux-exact-target-syntax-and-session-name-sanitization.md)
- [ADR-017: Explicit snapshots for session restore](../../../doc/decisions/017-explicit-snapshots-for-session-restore.md)
