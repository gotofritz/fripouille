# Design

## Context

| | luthor | miyagi | anklipper |
|---|---|---|---|
| Starts | a push to `main` | the `qa` job of `ci.yml`, on `main` | a push to `main` |
| Version from | the commits since the last tag | `pyproject.toml` | release-please |
| Who decides | every `feat`, `fix` or `perf` | the user, with `make release` | the user, by merging the release pull request |
| Names the project in | the paths of the zip | nothing | the path of the sources |

## Goals / Non-Goals

**Goals:** a new project of these kinds can publish a release without writing a workflow.

**Non-Goals:** changing what the three repositories do. Publishing to PyPI, the App Store or the Chrome Web Store, which none of them does.

## Decisions

### Each unit has file names of its own

frip knows a unit by its first file. `release.yml` belongs to `release-go`, and a second unit with that file would show up in every Go repository. So the files are `release-swift.yml`, `release-python.yml` and `release-extension.yml`. The workflow's *name* stays `Release`, because `github/retry` looks for that.

### `release-swift` needs `make/swift`

The workflow calls `make dist`, which leaves the zips in `.build/dist/`, and `mk/swift/latest-version-tag.sh`. It publishes whatever zip is there, so it need not know the app's name. The unit holds `next-version.sh`, `check-version-tag.sh` and `select-xcode.sh` in `.github/scripts/release-swift/`. The major version of Xcode stays in the repository's own `.xcode-version`.

The runner's label, `xcode-27`, is in the shared file. It has to agree with `.xcode-version`, and moves in all repositories with a new version of the unit.

### `release-python` runs after `CI`

In miyagi the release is a job in `ci.yml`, which is no shared file. As a workflow of its own it starts when the workflow `CI` has passed for a push to `main`, as `release-go` does, and checks out the commit that passed. It does nothing for a pull request, also one from a fork whose branch is called `main`.

It looks in every folder with a tracked `pyproject.toml` that sets up commitizen and a `CHANGELOG.md` beside it, and takes the tag from `tag_format`. So it also works for a project in a subfolder, and in a repository that never ran `make release` it does nothing and passes.

That is why every Python repository should have it, as with `release-go`. The work is in `.github/scripts/release-python.sh`, which can be tested without GitHub.

### `make release` goes in `mk/python.mk`

The recipe is miyagi's. The one thing that differs is the prefix of the tag, `v` unless `RELEASE_PREFIX` says otherwise. It leaves the user on a branch to push, and pushes nothing.

### release-please for extensions, not `make release`

nutrisho's extension uses commitizen, borrowed from the server beside it. An extension alone has no Python, and release-please needs nothing on the user's machine. anklipper has released with it up to 1.0.0.

### Signing waits for a person

The job that signs runs in the GitHub environment `store-publishing`, as in nutrisho: only that job can read the keys, and GitHub asks a reviewer first. anklipper reads them from the repository's secrets today. Without keys the release has the zips only, and the run says so.

frip does not check these secrets: it can see a repository's secrets and not an environment's.

### The unit builds with `make zip`

It is the target nutrisho has, and leaves the zips in `.output/`. anklipper gets one for its `pnpm build`. The job that runs it can only read; another attaches the zips.

### Actions are pinned

anklipper's workflow names its actions by version (`@v4`), the other two by commit. The shared file does it by commit.

## Risks / Trade-offs

- [The workflow of a repository's checks is not called `CI`, as in music-tools and yarkie] → `release-python` never starts there. The pull request that adds it renames the workflow, and the user guide says so, as it does for `release-go`.
- [Only a Mac can try `release-swift`] → luthor's workflow already builds without publishing on a pull request that touches it, and the shared one keeps that.
- [The first real release after the move fails] → for Swift and Python publishing is the last step, so a failure leaves a draft or nothing. release-please publishes before the zips are built, as in anklipper today, so there the job is run again.

## Migration Plan

The pull requests wait until the user rolls everything out together. nutrisho's `server/Makefile` has a `release` of its own: at its update of `make/python`, delete it and set `RELEASE_PREFIX := server-v`.

1. Merge this and install the new frip.
2. luthor, after `make/swift` is there: rename the workflow, move the three scripts, then `frip adopt github release-swift --pr`.
3. miyagi: move the job out of `ci.yml` and `release` into `mk/python.mk`, then `frip adopt github release-python --pr` and `frip adopt make python --pr`.
4. anklipper: the environment with the keys, `make zip`, the renamed workflow, then `frip adopt github release-extension --pr`.
5. The user chooses, for each other Python repository, between `frip setup github --pr` and `not_needed`.
