# Plan: `p` fails for dot-named dirs

Branch: `fix/p-cant-find-pane-cpp`

## ADR Review

- ADR-002 (Zero-configuration tmux execution): `p` must run tmux with `-f /dev/null` and inject minimal defaults at runtime. Any fix should remain compatible with the isolated tmux environment.
- ADR-012 (Separate Session Create from Attach): attach/switch uses `syscall.Exec` so anything that must happen must happen before attach. Relevant for where we place any additional tmux calls or logging.
- ADR-014 (Friendly errors with debug mode): user-facing errors should be concise; deeper detail should be behind `P_DEBUG`.
- ADR-015 (Strict owner/repo auto-naming): naming rules explicitly allow `.` in inferred names (`[A-Za-z0-9._-]`). This increases the likelihood of session/window names containing `.`.

Working hypothesis: tmux target syntax uses `.` to address panes (e.g. `window.pane`). If `p` generates a session/window name containing `.`, and then uses it in `tmux ... -t <name>` without disambiguation, tmux may interpret the suffix after `.` as a pane id and fail with `can't find pane: cpp`.

## Evidence / Root Cause

- Existing ledger entries show `p` created a session literally named `llama.cpp`:
  - `${XDG_STATE_HOME:-$HOME/.local/state}/p/session-log.jsonl` includes:
    - `{"action":"create","sessionName":"llama.cpp", ...}`
    - `{"action":"attach-existing","sessionName":"llama.cpp", ...}`
- In code, we pass `sessionName` directly as a tmux target without using exact-match syntax:
  - `internal/tmux/execute.go`:
    - `AttachToSession`: `execTmux("attach-session", "-t", sessionName)` and `switch-client` likewise.
    - `createDefaultWindows` / `configureSession`: build a target via string concatenation: `target := "-t" + sessionName` and then append window suffixes like `target+":0"`.
  - `internal/tmux/session.go`:
    - `display-message ... -t sessionName`.

tmux interprets `.` inside a target as a pane separator (`window.pane`). For `llama.cpp`, tmux may parse this as pane `cpp`, yielding the observed error: `can't find pane: cpp`.

## Fix Approach

Use tmux exact-name target syntax by prefixing `=` when passing user/session names as targets.

- Add a helper in `internal/tmux` (e.g. `exactTmuxName(name string) string`) returning `"="+name` (idempotent).
- Update all tmux invocations that use `-t sessionName` to use `-t exactTmuxName(sessionName)`.
- Stop building a combined `"-t"+sessionName` argument; pass `"-t"` and the target as separate args.


## Bug Details

### Steps to Reproduce

1. `cd /Users/wilmooreiii/Documents/src`
2. `mkdir -p modeling`
3. `mkdir -p llama.cpp`
4. `p llama.cpp`

### Expected

Create/attach a tmux session rooted at `/Users/wilmooreiii/Documents/src/llama.cpp`.

### Actual

Prints: `can't find pane: cpp`.

### Environment

- OS: Darwin 25.3.0 (arm64)
- tmux: 3.6a
- `p --version`: dev
- `which p`: `/Users/wilmooreiii/.asdf/shims/p`
- Repro from outside tmux

### Severity

Blocks work.

## Next Investigation Steps

1. Check for existing logs under `${XDG_STATE_HOME:-$HOME/.local/state}/p/` per ADR-063.
2. Search for tmux commands that target sessions/windows/panes using `-t <name>`.
3. Confirm whether `p` uses directory basename directly as a session name for directories like `llama.cpp`.
4. Identify the exact tmux command emitting `can't find pane: cpp`.
