# Releasing Side A

Pushing a version tag runs `.github/workflows/release.yml`. It tests Side A,
then builds macOS, Linux, and Windows binaries for Intel/AMD and ARM64,
creates a GitHub release with archives and checksums, and updates the
Homebrew and Scoop repositories through GoReleaser.

## One-time setup

1. Enable GitHub Actions for this repository if it is disabled.
2. Create a fine-grained personal access token owned by `ericonyourphone`.
   Select only `homebrew-sidea` and `scoop-sidea`, and grant repository
   **Contents: Read and write**. Set an expiration and renew it before expiry.
3. In `sidea` → Settings → Secrets and variables → Actions, create the
   repository secret `TAP_GITHUB_TOKEN` with that token. Do not commit it.
   The built-in `GITHUB_TOKEN` handles the release in `sidea`; the separate
   token is needed only for writing to the two package repositories.
4. Uploading workflow files with GitHub CLI requires a login with workflow
   permission: `gh auth refresh -h github.com -s workflow`.

## Validate without publishing

Open Actions → Release → Run workflow, choosing `main`. A manual run runs
checks and builds snapshot packages, but does not publish a release or update
either package repository. Inspect the run before making the first release.

## Publish a release

Start on `main` with a clean working tree. Update `CHANGELOG.md` with the
version's changes, commit it, and push it before tagging. For example:

```sh
git switch main
git pull --ff-only
make check
git tag -a v0.1.1 -m 'Side A v0.1.1'
git push origin v0.1.1
```

Use a new version each time. Do not move an existing release tag. The workflow
accepts `vMAJOR.MINOR.PATCH` and prerelease tags such as `v0.2.0-beta.1`;
the tagged commit must belong to `main`. Watch Actions → Release until both
jobs pass. Confirm the release contains six platform archives plus
`checksums.txt`, and check the new commits in `homebrew-sidea` and `scoop-sidea`.
The workflow generates release notes from commits; edit them on GitHub if needed.

Homebrew users can then run:

```sh
brew update
brew upgrade ericonyourphone/sidea/sidea
```

## Failures

Read the failed Actions step. An expired or missing `TAP_GITHUB_TOKEN` must
be renewed in repository secrets. Publication can partially succeed (for
example, release uploads may finish before a package repository write fails);
inspect the release and both package repositories before retrying. Do not
assume Homebrew was updated just because the GitHub release exists.

The release workflow pins GoReleaser and the action revisions. When updating
them, run configuration validation and the manual snapshot workflow before
tagging another release. `brews` is a deprecated GoReleaser publisher retained
for compatibility with the existing formula-based Homebrew installation.

If the release and its assets already exist but package updates failed, use
Actions → Recover package updates → Run workflow and enter the existing tag.
This verifies the six published archives against their release checksums and
updates only the Homebrew and Scoop files. It does not replace release assets.
Correct the package token permissions first. Re-running the full publishing
job after assets exist will fail with `already_exists` upload errors.
