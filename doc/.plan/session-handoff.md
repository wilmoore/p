# Session Handoff Ledger

Updated: 2026-05-06T05:14:19.211Z
Current session: session-2026-05-06T05-14-19-170Z-bf57e8a8

## Outstanding Snapshots (7)

1. [pending] session-2026-03-13T15-49-34-770Z-e487e396 — main (clean)
   File: doc/.plan/session-handoff/sessions/session-2026-03-13T15-49-34-770Z-e487e396.md
   Updated: 2026-03-13T15:49:34.770Z

2. [pending] session-2026-04-02T20-17-24-004Z-b0916696 — main (dirty)
   File: doc/.plan/session-handoff/sessions/session-2026-04-02T20-17-24-004Z-b0916696.md
   Updated: 2026-04-02T20:17:24.004Z

3. [pending] session-2026-04-14T00-40-46-781Z-25d6ebb8 — fix/p-cant-find-pane-cpp (dirty)
   File: doc/.plan/session-handoff/sessions/session-2026-04-14T00-40-46-781Z-25d6ebb8.md
   Updated: 2026-04-14T00:40:46.781Z

4. [pending] session-2026-04-14T01-02-59-434Z-3442856e — fix/p-cant-find-pane-cpp (dirty)
   File: doc/.plan/session-handoff/sessions/session-2026-04-14T01-02-59-434Z-3442856e.md
   Updated: 2026-04-14T01:02:59.434Z

5. [pending] session-2026-04-14T01-03-44-433Z-17e6e5a8 — fix/p-cant-find-pane-cpp (dirty)
   File: doc/.plan/session-handoff/sessions/session-2026-04-14T01-03-44-433Z-17e6e5a8.md
   Updated: 2026-04-14T01:03:44.433Z

6. [pending] session-2026-05-06T05-14-18-276Z-bda049fa — feat/session-snapshot-restore (dirty)
   File: doc/.plan/session-handoff/sessions/session-2026-05-06T05-14-18-276Z-bda049fa.md
   Updated: 2026-05-06T05:14:18.276Z

7. [pending] session-2026-05-06T05-14-19-170Z-bf57e8a8 — feat/session-snapshot-restore (dirty)
   File: doc/.plan/session-handoff/sessions/session-2026-05-06T05-14-19-170Z-bf57e8a8.md
   Updated: 2026-05-06T05:14:19.170Z

## Recent Activity

1. [acked] session-2026-03-05T15-13-35-847Z-c97f8d0f — fix/p-log-empty-history (dirty)
   File: doc/.plan/session-handoff/archive/session-2026-03-05T15-13-35-847Z-c97f8d0f.md
   Updated: 2026-03-10T12:37:57.019Z

## Commands

Run these from the client project root (adjust $HOME/.config if you use a custom config home):

- `node "$HOME/.config/opencode/bin/session-handoff.mjs" list` — show pending snapshots
- `node "$HOME/.config/opencode/bin/session-handoff.mjs" ack <id> [--note "done"]` — mark complete
- `node "$HOME/.config/opencode/bin/session-handoff.mjs" dismiss <id> --reason "why"` — abandon work
- `node "$HOME/.config/opencode/bin/session-handoff.mjs" write --trigger "/pro:session.handoff"` — capture a fresh snapshot

If you vendor the CLI into a repo instead:

- `node bin/session-handoff.mjs list|ack|dismiss|write ...`

Compatibility note: some older snapshot files may still mention `node bin/session-handoff.mjs ...`. If your repo does not contain that file, use the globally installed CLI commands listed above.

All snapshots live under `doc/.plan/session-handoff/sessions/`. Review each file before acknowledging or dismissing it.
