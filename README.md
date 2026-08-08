<p align="center">
  <img src="assets/hero.png" alt="p">
</p>
<p align="center">
  <strong>Minimal tmux session switcher</strong>
</p>
<p align="center">
  <a href="https://pkg.go.dev/github.com/wilmoore/p"><img src="https://pkg.go.dev/badge/github.com/wilmoore/p.svg" alt="Go Reference"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/License-MIT-blue.svg" alt="License: MIT"></a>
  <a href="https://github.com/wilmoore/p/releases"><img src="https://img.shields.io/github/v/release/wilmoore/p" alt="Release"></a>
</p>

---

## Why p?

Managing multiple tmux sessions shouldn't require mental overhead. Most session managers are overengineered—config files, plugins, complex workflows.

**p** does one thing well: get you into the right tmux session, fast.

```
p              # Pick a session
p .            # Start here
```

That's it.

---

## Features

- **Instant session switching** — fzf-like fuzzy filtering
- **Vim/Emacs keybindings** — `Ctrl+J/K` or `Ctrl+N/P` navigation
- **Zero configuration** — works immediately, ignores `~/.tmux.conf`
- **Styled by default** — dark theme with git branch in status bar
- **Vi copy mode** — `v` to select, `y` to yank (built-in)

---

## Installation

```bash
go install github.com/wilmoore/p@latest
```

**Requirements:** Go 1.24+, tmux

---

## Usage

### Quick Reference

```bash
p                  # Interactive session selector
p .                # Create session in current directory
p ~/projects/app   # Create session in specific directory
p savvyai/pr       # Create session named "savvyai-pr"
p ./revenue --name savvy-revenue   # Custom session name
p --log            # Inspect and relaunch from history
p --kill           # Kill current session (inside tmux)
p --kill --name api-server   # Kill a specific session
p --snapshot       # Save current sessions for later restore
p --restore        # Restore sessions from last snapshot
p --help           # Show help
p --version        # Show version
```

### Interactive Session Selector

Running `p` displays your tmux sessions:

```
Sessions:

   api-server
   frontend
   my-project      ← highlighted

> _
```

### Keybindings

| Key | Action |
|-----|--------|
| **Type** | Filter sessions |
| `↑` `↓` | Navigate |
| `Ctrl+K` / `Ctrl+P` | Navigate up (vim/emacs) |
| `Ctrl+J` / `Ctrl+N` | Navigate down (vim/emacs) |
| `Enter` | Attach to session |
| `Esc` / `Ctrl+C` / `q` | Cancel |

### Create Session from Directory

```bash
p .                             # Session named after current directory
p ~/projects                    # Session named "projects"
p savvyai/pr                    # Session named "savvyai-pr"
p src/savvyai/revenue --name savvy-revenue
```

- Session names default to the directory basename. As a convenience, `owner/repo` paths default to `owner-repo` (e.g. `savvyai/pr` -> `savvyai-pr`). You can always pin a custom label with `--name`.
- If a session name already exists and points at the same directory, `p` simply re-attaches instead of erroring.
- Already inside tmux? `p` switches the current client seamlessly.

### Session History

Forgot what you were working on yesterday? Use the history ledger:

```bash
p --log
```

You'll see the familiar selector populated with recent launches (session, action, timestamp, directories). Filter just like the main view, press **Enter** to relaunch a highlighted entry, or **Esc** to exit after inspecting. History is stored at `${XDG_STATE_HOME:-~/.local/state}/p/session-log.jsonl` (override with `P_HISTORY_PATH`).

### Kill Sessions

Kill the session you are currently attached to, or target one by exact name:

```bash
p --kill
p --kill --name api-server
```

`p --kill` requires an attached tmux client. From outside tmux, pass `--name`. Kills are immediate and do not prompt for confirmation.

### Session Snapshot & Restore

After a tmux server restart (or crash), restore your sessions:

```bash
# Save current state (do this before shutdown or periodically)
p --snapshot

# After tmux server restarts, restore all sessions
p --restore
```

Snapshot captures:
- All running session names and directories
- Window names and per-window paths

Restore recreates sessions that aren't already running, applying `p`'s standard configuration (vi-mode, styling, default windows).

Snapshot is stored at `${XDG_STATE_HOME:-~/.local/state}/p/snapshot.json`.

### Workflows

**Create a new project:**

```bash
mkdir something-new && p !$
```

> `!$` is bash/zsh history expansion—it's the last argument from the previous command. In other shells (fish, POSIX sh), type the path explicitly: `mkdir my-project && p my-project`

**Quick session switch:**

```bash
p
# type to filter
# Enter to attach
```

Type a few characters to fuzzy filter, then hit Enter. This is the core loop—muscle memory kicks in fast.

**From anywhere:**

```bash
p ~/projects/api
```

No need to `cd` first. The path resolves automatically.

### Environment Variables

**Default Windows:**

Set `P_WINDOWS` to configure default windows for new sessions (comma-separated).

```bash
export P_WINDOWS=home,vim,server
p ~/projects/app
# Creates session 'app' with windows:
# 0: home
# 1: vim
# 2: server
```

Default: `home,cmd`

---

## How It Works

1. **Lists** existing tmux sessions
2. **Filters** as you type (case-insensitive)
3. **Attaches** to selection (or switches if inside tmux)

All tmux commands use `-f /dev/null` to bypass your config. This ensures consistent behavior everywhere.

---

## tmux Configuration

`p` injects sensible defaults into every session:

### Status Bar
- Dark gray background with git branch display
- Session name on the left, current branch on the right
- Clean, minimal aesthetic

### Vi Copy Mode
Once in a `p`-managed session, copy mode uses vi bindings:
- `v` — begin selection
- `y` — copy and exit

These work regardless of your `~/.tmux.conf`.

---

## Development

```bash
make help      # Show all targets
make dev       # Build and install locally
make check     # Run fmt, vet, test
make lint      # Run golangci-lint
```

### Project Structure

```
p/
├── main.go              # CLI entry point
├── internal/
│   ├── tmux/            # tmux session management
│   │   ├── list.go      # Session listing
│   │   └── execute.go   # Attach/create/configure
│   └── ui/
│       └── selector.go  # Interactive picker
└── doc/
    └── decisions/       # Architecture Decision Records
```

---

## Philosophy

**p** follows these principles:

1. **Zero config** — No dotfiles, no setup, no surprises
2. **Fast startup** — Single binary, instant launch
3. **Predictable** — Same behavior on every machine
4. **Minimal** — One job, done well

---

## License

[MIT](LICENSE)
