# Spike: Session Store/Restore Facility

**Date:** 2026-05-06
**Branch:** `spike/session-store-restore-facility`
**Status:** Exploration complete, POC implemented

## Question

> Does P already have a facility that stores and restores the session if I kill the server?

## Answer

**Partial yes.** P had session history persistence via `p --log`, but no automatic restore capability.

### What Existed Before

- **Session Ledger** (`~/.local/state/p/session-log.jsonl`): Records every attach/create with session name, target directory, timestamp
- **History Replay** (`p --log`): Interactive selector to relaunch past sessions
- **Limitation**: No window state captured, no bulk restore, manual selection required

### What Was Missing

| Capability | Before | After |
|------------|--------|-------|
| Session name persistence | ✅ | ✅ |
| Working directory persistence | ✅ | ✅ |
| Window names | ❌ | ✅ |
| Per-window paths | ❌ | ✅ |
| Bulk restore | ❌ | ✅ |
| Point-in-time snapshot | ❌ | ✅ |

## Proof-of-Concept Implementation

### New Commands

```bash
p --snapshot    # Save current sessions state
p --restore     # Restore sessions from last snapshot
```

### Data Flow

```
┌─────────────────┐     ┌──────────────────┐     ┌─────────────────┐
│  p --snapshot   │────▶│  snapshot.json   │────▶│  p --restore    │
│                 │     │                  │     │                 │
│ • List sessions │     │ • Timestamp      │     │ • Load snapshot │
│ • Get windows   │     │ • Sessions[]     │     │ • Skip existing │
│ • Get paths     │     │   - name         │     │ • Create new    │
│                 │     │   - path         │     │ • Restore wins  │
│                 │     │   - windows[]    │     │                 │
└─────────────────┘     └──────────────────┘     └─────────────────┘
```

### Files Changed

1. **`internal/history/ledger.go`**
   - `Window` struct (index, name, path)
   - `Entry.Windows` field for per-attach capture
   - `SessionSnapshot`, `Snapshot` types
   - `SaveSnapshot()`, `LoadSnapshot()` functions

2. **`internal/tmux/session.go`**
   - `ListWindows(sessionName)` function

3. **`internal/tmux/execute.go`**
   - Exported `ConfigureSession()`, `CreateDefaultWindows()`

4. **`main.go`**
   - `--snapshot`, `--restore` commands
   - Window capture in `logLaunch()`

### Snapshot Format

```json
{
  "ts": "2026-05-06T00:01:43Z",
  "sessions": [
    {
      "name": "my-project",
      "path": "/Users/me/src/my-project",
      "windows": [
        {"index": 0, "name": "home", "path": "/Users/me/src/my-project"},
        {"index": 1, "name": "cmd", "path": "/Users/me/src/my-project"}
      ]
    }
  ]
}
```

## Critical Lesson: Ledger vs Snapshot

During exploration, an initial implementation that restored from the **full ledger history** caused problems:

```
# BAD: Restores ALL unique sessions ever touched (46+ sessions!)
restoreFromHistory() → reads session-log.jsonl → restores everything
```

This is dangerous because the ledger accumulates every session ever created/attached, not just currently active ones.

**Solution:** The `--snapshot` approach captures point-in-time state of what's actually running:

```
# GOOD: Restores exactly what was running at snapshot time
p --snapshot  → saves current 11 sessions
p --restore   → restores only those 11
```

**Key insight:** Restore must work from an explicit snapshot, not from accumulated history.

## What This Does NOT Restore

- Pane splits within windows
- Running processes/commands
- Scroll history / buffer content
- Environment variables
- tmux hooks or custom bindings

For full state restoration, tools like tmux-resurrect are needed. P's approach is intentionally minimal: restore *which projects* you were working on, not the internal tmux state.

## Recommended Workflow

```bash
# Before shutdown or periodically
p --snapshot

# After tmux server restart
p --restore

# Then attach to desired session
p
```

## Future Considerations

1. **Auto-snapshot on attach**: Could snapshot before each `p` attach to always have recent state
2. **Snapshot rotation**: Keep last N snapshots for recovery options
3. **launchd/cron integration**: Periodic auto-snapshot
4. **tmux hook**: Snapshot on session-closed event

## Decision

**Promoted to feature.** The spike produced working code that will be cleaned up, tested, and documented.

## Related ADRs

- ADR-011: Session History Ledger
- ADR-012: Separate Session Create from Attach
