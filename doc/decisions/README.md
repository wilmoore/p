# Architecture Decision Records

This directory contains Architecture Decision Records (ADRs) documenting significant technical decisions.

## What is an ADR?

An ADR captures the context, decision, and consequences of an architecturally significant choice.

## Format

We use the [Michael Nygard format](https://cognitect.com/blog/2011/11/15/documenting-architecture-decisions).

## Naming Convention

- Filename: `NNN-kebab-case-title.md` (e.g., `001-use-cdpath-for-discovery.md`)
- NNN = zero-padded sequence number (001, 002, 003...)
- Title in heading must match: `# NNN. Title` (e.g., `# 001. Use CDPATH for Discovery`)

## Index

- [001. Use CDPATH as sole discovery mechanism](001-use-cdpath-for-discovery.md) *(superseded by 006)*
- [002. Zero-configuration tmux execution](002-zero-config-tmux-execution.md)
- [003. Collision-free session naming with hash suffix](003-collision-free-session-naming.md) *(superseded by 006)*
- [004. Stack-based drill-down navigation](004-stack-based-drill-down-navigation.md) *(superseded by 006)*
- [005. Color-agnostic status bar styling](005-color-agnostic-status-bar.md) *(superseded by 006)*
- [006. Simplify to session-only mode](006-simplify-to-session-only.md)
- [007. Alternate screen buffer for selector display](007-alternate-screen-buffer-for-selector.md)
- [008. Inject Runtime Configuration into tmux Sessions](008-inject-runtime-configuration.md)
- [009. Configurable Default Windows for New Sessions](009-configurable-default-windows.md)
- [010. Apply Global Window Style for Consistent Backgrounds](010-global-window-style.md)
- [011. Session History Ledger and Duplicate Attach](011-session-history-ledger.md)
- [012. Separate Session Create from Attach](012-separate-session-create-from-attach.md)
- [013. Shared Selector Engine for Terminal UI](013-shared-selector-engine.md)
- [014. Friendly Errors with Opt-in Debug Detail](014-friendly-errors-with-debug-mode.md)
- [015. Strict owner/repo session auto-naming](015-strict-owner-repo-session-auto-naming.md)
- [016. tmux exact-target syntax and session name sanitization](016-tmux-exact-target-syntax-and-session-name-sanitization.md)
- [017. Explicit snapshots for session restore](017-explicit-snapshots-for-session-restore.md)
