---
name: verify
description: Verify Side A on Windows or macOS. Runs the tests and vet, renders demo snapshots at 60, 100 and 140 columns, and inspects them. Use before committing or when asked to verify a change.
---

# Verify Side A

Run every step from the repository root, and report each one as passed,
failed, or blocked.

## 1. Checks

macOS:

```sh
make check
```

Windows (no `make`):

```sh
go test -tags demo ./...
go vet -tags demo ./...
git diff --check
```

## 2. Snapshots

Build outside the repository, in a temporary directory (`$OUT` below; use
`sidea.exe` on Windows):

```sh
go build -tags demo -o "$OUT/sidea" .
"$OUT/sidea" demo snapshot --width 60
"$OUT/sidea" demo snapshot --width 100
"$OUT/sidea" demo snapshot --width 140
"$OUT/sidea" demo snapshot --width 140 --search "Pink Floyd"
```

Read the output; exit code 0 is not enough. Check that:

- borders line up and no line wraps or runs past the width
- 60 columns shows one pane, 100 shows two, and 140 shows library, cassette,
  and songs side by side
- the playing track, progress bar, spectrum, and status line are present
- nothing is cut off mid-character, and no "working" state is stuck

If the built program is blocked on Windows, this test draws the same frames:

```sh
go test -tags demo ./ui -run TestDemoSnapshots -v
```

Snapshots do not cover artist pages. For those, rely on tests in `ui/`.

## 3. Windows Smart App Control

"An Application Control policy has blocked this file" (or "Permission denied"
on the built program) means Windows refused to run it. Report those tests and
snapshots as blocked, never as passed or failed. Do not turn Smart App Control
off, or rebuild repeatedly until a binary is accepted. Run this skill on macOS
to finish.
