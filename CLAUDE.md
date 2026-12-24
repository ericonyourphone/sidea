# CLAUDE.md

Side A (`sidea`) is a terminal Spotify player written in Go with Bubble Tea.
It is derived from Waxon (see `UPSTREAM.md`).

## Put interface work in `ui/`, not `app/`

The running player is `ui.Model`: both `main.go` and `sidea demo` start
`ui.NewModel`. `app.Model` is the inherited Waxon interface. Nothing outside
the tests constructs it, so a feature added there compiles and passes tests
but never reaches users.

`app/` is still live for themes, options, first-run setup, art modes, and the
library snapshot. Before changing anything there, check it is reachable from
`main.go`, `setup_main.go`, or `ui/`.

`docs/inherited-reference.md` describes the old interface. `README.md`
documents the current controls; update it when they change.

## Commands

```sh
make build    # go build -tags demo, writes ./sidea
make check    # go test -race, go vet (both -tags demo), git diff --check
go test -tags demo ./ui -run TestName
```

Always pass `-tags demo`. Without it the `demo` package and `sidea demo`
are left out of the build.

`make` is optional on Windows; run the `go` commands directly. If Smart App
Control is on, it can block freshly built binaries, including test binaries
("An Application Control policy has blocked this file"). That is not a test
failure, but it does mean those tests did not run. Report it that way.

## Checking interface changes

Render the real interface offline, with no Spotify login:

```sh
./sidea demo snapshot --width 60
./sidea demo snapshot --width 100
./sidea demo snapshot --width 140 --search "Pink Floyd"
```

The layout changes below 78 columns and at 110, so check all three widths.
The minimum size is 60x20. Snapshots cover the main view and search popup
only; other views, such as artist pages, need tests in `ui/`. The `verify`
skill in `.claude/skills/verify/` runs all of this.

New behaviour needs a test in the package that ships it.

## Layout

- `ui/`: current interface
- `source/`: the `RichSource` interface that `spotify/` and `demo/` implement
- `spotify/`, `auth/`: Spotify API access and login
- `player/`, `spectrum/`: librespot playback, native audio, FFT analyzer
- `cli/`: one-shot commands
- `media/`: system media keys and Now Playing

## Releases

Pushing a `v*` tag publishes binaries and updates the Homebrew and Scoop
packages. Never push a tag without being asked. See `docs/RELEASING.md`.
