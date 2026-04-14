# 016. tmux exact-target syntax and session name sanitization

Date: 2026-04-13

## Status

Accepted

## Context

Session names are derived from directory basenames via filepath inference. This allows names with dots, slashes, and other special characters (per ADR-015). However, tmux interprets dots (`.`) as pane separators in target specifications (`session.window:pane` syntax).

When `p` was invoked with `p llama.cpp`, the directory basename `llama.cpp` was used as the session name. tmux then sanitized it to `llama_cpp` when creating the session, but `p`'s subsequent operations tried to reference the unsanitized `llama.cpp`, causing the error: `can't find pane: cpp` (tmux parsing `llama.cpp` as window `llama` pane `cpp`).

## Decision

1. **Preemptively sanitize session names** to match tmux's character rules before using them internally.
   - tmux sanitizes invalid characters to underscores (any character outside `[A-Za-z0-9._:@-]` becomes `_`).
   - This is done in `SanitizeSessionName()` immediately after name inference in `buildSessionSpec()`.

2. **Use tmux exact-target syntax** for all session/window references.
   - Prefix targets with `=` (e.g., `-t =llama_cpp`) to force exact name matching.
   - This prevents tmux from parsing special characters.
   - Applied consistently to `attach-session`, `switch-client`, `set-option`, and other tmux commands that accept `-t`.

## Consequences

**Positive:**
- Directories with dots (e.g., `llama.cpp`, `express.js`) now work correctly.
- Session name expectations are aligned with tmux's behavior early in the flow.
- Exact-target syntax is robust against edge cases with special characters.
- No user-visible changes—purely internal handling.

**Negative:**
- Two-step fix: sanitization + exact-target syntax both required.
- Character sanitization rules are somewhat restrictive (underscores replace most special chars).
- Requires coordination across multiple code paths (`AttachToSession`, `createDefaultWindows`, `configureSession`, etc.).

## Alternatives Considered

1. **Only use exact-target syntax without sanitization** - Rejected because tmux still sanitizes during creation, causing a mismatch.

2. **Query tmux after session creation to get the actual name** - Rejected because it adds latency and complexity; preemptive sanitization is cleaner.

3. **Restrict session names to alphanumerics and hyphens** - Rejected because ADR-015 explicitly allows dots for owner/repo naming (e.g., `savvyai.pr`).

4. **Escape special characters in targets** - Rejected because tmux does not support escaping in target syntax.

## Related

- ADR-003: Collision-free session naming (establishes that names are derived from directories)
- ADR-015: Strict owner/repo session auto-naming (allows dots in inferred names)
- Planning: `doc/.plan/.done/fix-p-cant-find-pane-cpp/`
- Issue: #5 (`p llama.cpp` fails with `can't find pane: cpp`)
- Commits:
  - `895ab35`: fix: use tmux exact-target syntax for session/window names
  - `41b18db`: fix: sanitize session names to match tmux's character rules
