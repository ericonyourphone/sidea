# Side A changes

## 0.1.3

- Add the `retro82` color theme (deep midnight navy background, sunset peach
  accent, warm cream text/cassette label, and retro seafoam-teal secondary
  tones).

## 0.1.2

- Add **Play Top Songs** and once-per-launch 100% startup volume to the active
  `ui/` interface (playing artist-page songs directly).
- Add playlist search and playback to the search popup.
- Enable GitHub Actions CI on every push and pull request and bump Go and
  workflow dependencies.
- Fix pagination command handling on `up`/`pgup`/wheel-up, wire `CheckUpdate`
  and `NewVersion()` into `ui.Model`, scroll the device picker, fit help at
  height 20, enforce rate-limit cooldowns, and save themes asynchronously.
- Fix legacy `/playlists/{id}/tracks` JSON decoding and `*APIError` mapping in
  `wrapPlayerError` for podcast episodes.
- Fix `lyrics` body limits, `ErrUnreachable` classification, and singleflight
  context isolation; retry readiness on timed-out native audio init.
- Fix single-read config parsing, macOS/Linux media cleanup and shutdown races,
  `SIDEA_LOG` FD cleanup, CLI argument/device lookup bugs, and onboarding
  client ID validation/display.
- Harden release automation: skip Homebrew/Scoop uploads for prereleases,
  anchor Homebrew formula recovery updates, and drop publishing secrets from
  snapshot validation.

## 0.1.0 development

- Introduce a cassette terminal interface with a separate library, queue,
  progress bar, and clickable transport controls.
- Reuse the upstream Spotify client, authentication, media support, and eight
  themes with a separate Side A config directory.
- Include native Mac playback and a live dotted FFT spectrum.
- Add track search, saved-album and playlist browsing, device selection,
  library pagination, and theme persistence.
- Add an offline interactive demo and reproducible terminal snapshots.
- Retain upstream license and attribution; remove inherited publishing
  automation that refers to the original project's releases.

- Distinguish restricted playlists, failed loads, and genuinely empty
  collections. Preserve the restriction message and offer whole-playlist
  playback with Enter when Spotify will not expose individual tracks.

- Open Spotify search in a centered popup with artist, song, and album
  categories, keyboard/mouse navigation, and preserved background state.

- Match the cassette reference with a pixel case, label, twin reels,
  raised Play/Pause/Previous/Next buttons, and a shared player panel.
- Distinguish the playing song from keyboard selection and show the current
  song above upcoming queue tracks without changing queue skip offsets.
- Replace the upright dotted analyzer with solid, centered spectrum bars.
