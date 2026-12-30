# Share the release workflows beyond Go

## Why

A new Go project gets its releases from `github/release-go`. One in Swift, Python or TypeScript has to take them out of another repository, although luthor, miyagi and anklipper each have a release that works (#57). One repository is enough to start a unit from.

## What Changes

Three units, each starting from the repository that does it today:

| Unit | From | For | What it does |
|---|---|---|---|
| `github/release-swift` | luthor | Mac apps in Swift | on a merge that releases, builds the app and publishes its zip, checksum and provenance |
| `github/release-python` | miyagi | Python | publishes the version that a merged `make release` pull request carries, with its section of `CHANGELOG.md` |
| `github/release-extension` | anklipper | browser extensions | keeps a release pull request open with release-please; on its merge publishes the zips and the add-on signed by Mozilla |

- `make/python` gets `make release`, which prepares the pull request (#25). miyagi has it in its own `Makefile`.
- A github unit can be for a kind of project, as in the agents strand: a Swift package without an app has nothing to zip.
- Nothing changes in how a repository releases today.

Not part of this:

- One way to release for every language, and whether releases on every merge should stop: #25.
- The CI workflows, which differ in more than their names: #57.
- nutrisho, which releases two parts with tags of their own. It keeps its workflows and says so under `not_needed`.
- Rust: griot has no code yet.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `strand-github`: the three units, who should have them, and what `release-swift` and `release-python` do.

## Impact

- `internal/strand/github.go`: three rows, and a column for functions.
- `.github/workflows/` and `.github/scripts/` hold no copies here: the units start in luthor, miyagi and anklipper, as the audits for Python and JavaScript did.
- `.claude/hooks/check-shared-files.sh`, which is part of `agents/common`: the files of the units.
- The user guide.
- After the merge, a pull request each in luthor, miyagi and anklipper, and later in the Python repositories that want releases.
