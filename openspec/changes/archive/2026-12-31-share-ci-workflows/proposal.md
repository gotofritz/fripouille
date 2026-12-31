# Share the CI workflows, the coverage badge and the pull request template

## Why

They are the last files of the github strand that each repository still writes for itself (#57, #55). A new project has to copy its CI from another repository, and the copies have drifted: five Python repositories check the same `make qa` in five ways, under four names. The shared release and retry workflows watch a workflow called `CI`, which music-tools and yarkie do not have.

The coverage badge is made in several ways too, each pushing to a `badges` branch from a job that may write to the repository. In music-tools and yarkie that step fails today, so `main` is red although every check passes.

## What Changes

**CI.** One workflow for each language, all called `CI`, which sets up the tools and runs `make qa` in every folder with a project of the language:

| Unit | Starts in | Besides `make qa` | Check to wait for |
|---|---|---|---|
| `github/ci-python` | miyagi | `make e2e`, the browser tests, where a project has them | `Python checks` |
| `github/ci-go` | fripouille | the race detector, the release's builds, and tests on the systems the project is released for | `Go checks` |
| `github/ci-javascript` | anklipper | | `JavaScript checks` |
| `github/ci-swift` | luthor | the package's tests on Linux | `Swift checks` |

- `main` waits for these checks by itself, as it does for the title check. A new repository then needs nothing in `infra/main.tf`.
- Two files of the repository's own, both optional, change what the workflow does: `.github/scripts/ci-setup.sh` installs what the checks need, such as ffmpeg, and `.github/scripts/code-changed.sh` says when a pull request changes nothing that a language's checks read, so that they can be skipped.
- The version of golangci-lint moves from each repository's `quality-check.yml` into `make/go`.

**Coverage badge.** A line in the README, and nothing else: shields.io reads `COVERAGE_MIN` from the Makefile on `main` and shows `coverage ≥ 95%`. CI fails below that number, so the badge is true while `main` is green. No branch, no job, no write permission. It shows the minimum and not the exact figure. **`make coverage-badge` goes away** from `make/python`.

**nutrisho comes along.** It has two parts, in Python and TypeScript, and shares both workflows with the others: the server with crm-jobs and the other Python projects, the clipper with anklipper. For that the shared releases have to fit a repository with two parts:

- A release waits until every workflow called `CI` has passed for the commit, not only the first.
- `github/release-extension` works in a folder, and starts from nutrisho's way of releasing: `make release` prepares a pull request, and its merge publishes. **anklipper leaves release-please.** Its release pull request is opened by GitHub's bot, so the checks `main` requires never run on it: the one for 1.0.1 has waited without a check since 26 December. miyagi releases as nutrisho does already.
- Installed copies of an extension that names an update address hear of the new version, as nutrisho's do.

**Pull request template.** `github/pr-template`, one short template for every repository.

Not part of this:

- The blog's Hugo workflows, which are one of a kind.
- nutrisho's check that the specs of both parts have their tests. It stays in a workflow of its own, `specs.yml`.
- Rust: griot has no code yet.
- Renovate and Dependabot, which belong with the tooling strand's work.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `strand-github`: the four CI units, the template, who should have them, what the workflows do, which checks the settings require, and what the releases wait for.
- `strand-make`: where the version of golangci-lint is, no `coverage-badge`, and `make release` for extensions.

## Impact

- `internal/strand/github.go`: five rows. `.claude/hooks/check-shared-files.sh`: their files.
- `infra/modules/repository/` and `terraform.yml`, the `github/settings` unit: the checks of the CI units.
- `mk/go/install-golangci-lint.sh`, and in miyagi `mk/python.mk`.
- Here, `ci-go.yml` takes the place of `ci.yml` and `quality-check.yml`.
- The user guide, the developer guide and `AGENTS.md`.
- timbuktu tests on macOS after a merge and no longer on each pull request. podcast-creator, released for macOS only, is tested there for the first time.
- At the rollout, each repository changes its checks in two pull requests, and the `badges` branches can be deleted.
