# Plan

## Goal

Reduce friction for the common workflow `p owner/repo` by auto-deriving a stable session name (`owner-repo`) when `--name` is not provided.

## Requirements

- If the provided path argument is exactly two clean relative segments (e.g. `savvyai/pr`) and `--name` is omitted, default session name to `owner-repo` (e.g. `savvyai-pr`).
- Otherwise, preserve current behavior: default session name is the basename of the resolved directory.
- `--name` always wins.
- Keep behavior deterministic and non-opportunistic (no path discovery, no guessing beyond the specified pattern).

## Definition: "two clean relative segments"

- Input path does not start with `/`, `~`, or `.`
- Input path contains exactly one `/` separator: `segA/segB`
- Both segments are non-empty and not `.` or `..`
- Segments contain only ASCII `[A-Za-z0-9._-]`

## Implementation Steps

1. Extract session name inference into a pure helper in `main.go`.
2. Implement `owner/repo -> owner-repo` inference gated by the rules above.
3. Add unit tests covering positive and negative cases.
4. Update docs (`README.md` + CLI help text) to mention the new default.
5. Run `gofmt` and `go test ./...`.
6. Run `coderabbit --prompt-only`.

## Test Cases

- `savvyai/pr` -> `savvyai-pr`
- `foo/bar` -> `foo-bar`
- `./foo/bar`, `../foo/bar`, `/foo/bar`, `~/foo/bar` -> fall back to basename behavior
- `foo/bar/baz` -> fall back to basename behavior
- `foo/..` or `./bar` or `foo//bar` -> fall back to basename behavior
- `foo/bar` with `--name x` -> `x`

## Related ADRs

- `doc/decisions/015-strict-owner-repo-session-auto-naming.md`
