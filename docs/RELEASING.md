# Releasing

## Version numbers

`MAJOR.MINOR.PATCH` ([SemVer](https://semver.org)), tag `vMAJOR.MINOR.PATCH`, release title `Omni MAJOR.MINOR.PATCH`. The number
without the `v` is what `scripts/release.ps1 -Version` takes, what the program reports, and what the update check compares.

- **While MAJOR is 0** (now): a new feature or a change in how something behaves bumps MINOR (`0.3.0` to `0.4.0`); a fix that
  adds nothing bumps PATCH (`0.4.0` to `0.4.1`). Nothing is promised to stay compatible between MINORs.
- **1.0.0** is cut when the product is something a stranger could install and rely on: signed or otherwise trusted to run, and an
  update path that has crossed more than one release in practice. From then on MAJOR is for a break in what a person relies on
  (a config or data file that no longer loads, a changed hotkey default), MINOR for features, PATCH for fixes.
- No calendar versions, no build numbers. A pre-release is `X.Y.Z-beta.N` (or `X.Y.Z-rc.N`) and is marked as a pre-release on
  GitHub; the update check treats it as older than `X.Y.Z` and orders pre-releases of one number as SemVer does (`beta.2` after
  `beta.1`, `beta.10` after `beta.9`, `rc.1` after the betas). Only people who turned on **Get beta versions** (Settings, About;
  `beta_updates`) are offered one; everyone else sees the latest release.
- Test builds (`scripts/release.ps1` with no `-Version`) are named by date and commit and are not releases.

## Betas

A beta is what is on `dev`, for the people who turned on **Get beta versions**, before it is ready for `main`. Nobody cuts one by
hand: **every push to `dev`** (a merged pull request) makes the next beta. A push that changes only documentation or workflows
(`*.md`, `docs/`, `.github/`) makes none.

- **Its number** is the minor after the latest release, and the beta after the highest of it so far: after `1.7.0` the betas are
  `1.8.0-beta.1`, `1.8.0-beta.2` and so on. Once `1.8.0` is released from `main`, the next push to `dev` makes `1.9.0-beta.1`.
- **The Release workflow** builds both systems as for a release, makes the tag on the commit it built, creates a pre-release
  titled `Omni 1.8.0 (beta)` with GitHub's generated notes, and the Mac job publishes it once every file is on it and its digest
  checked. Betas from `dev` run one at a time, so two quick merges cannot take the same number. A build that fails makes no beta.
- **People on the beta channel** are offered it at their next daily check, or at once from Settings > About. They see one offer a
  day at most, always the newest beta.
- **Leaving the channel** keeps the beta they have until the release it leads to (`1.8.0` is newer than any `1.8.0-beta`). Nobody
  is moved back to an older version: an older Omni refuses a `config.toml` with settings it does not know.
- A beta can still be made by hand, without a merge: `git tag v1.8.0-beta.5 <sha on dev>` and `git push origin v1.8.0-beta.5`
  (the workflow checks the tag is on `dev`). Pick a number above the highest one, or the next automatic beta will take it.

## Cutting a release

1. `dev` is merged into `main` by pull request (the owner merges), then `main` is the only source of a release.
2. Tag the merge commit and push the tag: `git tag vX.Y.Z <sha of main>` and `git push origin vX.Y.Z`. The Release workflow
   (`.github/workflows/release.yml`) refuses a tag that is not on `main`, builds the zip and the installer on a clean Windows
   machine with `scripts\release.ps1`, runs the installer for real (`scripts\test-installer.ps1`), attaches a build-provenance
   attestation, and makes a **draft** release `Omni X.Y.Z` with both files, checking that GitHub's digest of each is the one built.
   A second job then builds the Mac files on a clean Mac with `scripts/release-mac.sh` (`Omni.app` in `omni-X.Y.Z-macos-arm64.zip`, signed ad hoc, and `install.sh`), runs
   `scripts/test-package-mac.sh` (install.sh against that zip, the bundle, the program started in Finder's bare environment), attests both files and adds them to the same draft with the same digest check.
   If the Mac job fails the draft still holds the Windows files; fix it, delete the draft and the tag, and tag again.
   By hand (`gh workflow run release.yml`) it only uploads the files as an artifact. On a machine with Inno Setup,
   `scripts\release.ps1 -Version X.Y.Z` makes the same two files in `dist\` (the zip alone if the compiler is missing).
3. Smoke-test the files from the draft with a clean profile (`APPDATA` and `LOCALAPPDATA` pointed at an empty folder, and `OMNI_INSTANCE=x`
   to run beside the launcher in use): it starts, the setup guide opens, Settings > About says `X.Y.Z`. On a Mac, run `install.sh` from the draft's file
   (it fetches the *latest published* release, so for a draft use `OMNI_API` as the script's header says, or open the zip by hand) and go through the checklist in the macOS spec, section 10.
4. Write the notes in the draft (they say what a person gets, not what changed in the code, and name anything that does not work
   yet) and publish it.
5. Download the published zip and compare its SHA-256 with the digest GitHub shows. The one-click update installs only a file that
   matches that digest, so a release without one cannot be installed from the program. (The update looks for the zip by name; the
   installer is for people installing, and is never fetched by the program.)
6. Bring `dev` up to date with `main`.

## Builds from before the rename

Releases up to `0.9.0` were called AGI. Their update button looks for `agi-X.Y.Z-windows-x64.zip` holding `agi.exe`, so a person on one of
them is offered a release only if it carries that file too. For as long as such people matter, add it to each release: the same
`omni.exe` copied to `agi.exe`, zipped as `agi-X.Y.Z-windows-x64.zip`, uploaded with `gh release upload vX.Y.Z` before publishing.
On its first start the program moves the settings from the `AGI` folders and keeps using the engine where it is
(`cmd/omni/migrate.go`).
