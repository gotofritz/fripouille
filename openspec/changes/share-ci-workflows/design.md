# Design

## Context

Measured on `main` of the repositories, 2026-12-30:

- Python: crm-jobs, copier-python-template, miyagi, music-tools and yarkie run `uv sync` and `make qa`. They differ in the versions of the actions (`checkout@v4` to a pinned v7, `setup-uv` v2 to v10), in ffmpeg (music-tools), and in the folder (yarkie's project is in `tools/`).
- Go: fripouille, timbuktu and podcast-creator have the same jobs. podcast-creator lints with golangci-lint 2.5.0, the others with 2.12.2. timbuktu's `ci.yml` still has a vulnerability scan that `audit-go` does too.
- `mk/go/install-golangci-lint.sh`, a shared file, reads the version from `quality-check.yml`, which is a repository's own.
- The failing badge steps: music-tools' `coverage report` finds nothing to report, yarkie's `coverage-badge` misses `pkg_resources`.

## Goals / Non-Goals

**Goals:** a new project gets its CI, its required check and its template from `frip setup`. The badge has nothing that can break in the repository.

**Non-Goals:** one workflow for every language. A dashboard of coverage.

## Decisions

**One file for each language, all named `CI`.** That follows the audits, and `Languages` already says who needs which. One file for all would have a macOS job in every repository, and frip would then expect `github/retry` everywhere. `release-go`, `release-python` and `retry` find the workflow by the name `CI`. The last job of each has a name of its own, so a repository with two languages can require both. In such a repository a release starts when the first of the two has passed: that is why nutrisho keeps its own workflows.

**The checks are `make qa`.** What a repository adds to `qa` is checked in CI without a change to the workflow. So hooks of pre-commit that CI runs today (copier-python-template, anklipper) become a target that `qa` depends on.

**One required check, the last job.** It fails when another job failed or was cancelled, and passes when they were skipped. Jobs can then change in the shared file without a change to any repository's settings.

**The settings require it by themselves.** The module reads the workflow files, as it does for `pr-title.yml`, and requires the check only when the file has the job.

**Systems come from GoReleaser's configuration.** A project is tested where it is released: `goos` in `.goreleaser.yml`, or all three when it says nothing. That needs no new setting. Tried on the three repositories: fripouille and timbuktu give `darwin linux windows`, podcast-creator `darwin`. Linux is always tested, because `make qa` runs there. macOS runs only after a merge, as in fripouille today, since those runners are often missing. A failure there still stops the release. The job says `macos-latest` in the file, so frip sees that the repository needs `retry`.

**`goreleaser build --snapshot` replaces the six cross-compile jobs.** It builds what the release will build, with its flags. It took 57 seconds for all six in this container, and 9 for podcast-creator.

**Two optional scripts, not settings.** Actions variables are not in the repository, and an extra workflow file would be outside `CI`. `code-changed.sh` exists in fripouille and stays its own, because what is safe to skip differs: luthor checks `docs/code-map.md`. Without the script everything runs.

**The badge shows the minimum.** Other ways to do without a branch show the exact figure but need upkeep: GitHub Pages needs a site and a job that can publish in each repository, a gist needs a token that expires, Codecov an account. shields.io calls its regex badge experimental. If it goes, one line in each README changes. The badge was tried on miyagi, yarkie, crm-jobs, luthor and nutrisho, and shows the right number. It needs a public repository and `COVERAGE_MIN :=` in the Makefile itself. The user guide has the line to copy. frip does not check it: a badge is text in a README, not a file to compare.

**The template says little.** Agents and people fill it in, so it asks for what differs between pull requests: what and why, that a test failed first, that the checks pass, that specs and documents are up to date. It names no language.

## Risks / Trade-offs

- A pull request that removes a required check's job waits for ever → two steps, below.
- Lint and coverage run one after the other in `make qa`, where Go has two jobs today (87 and 69 seconds in fripouille) → timbuktu's tests on Windows take 111 seconds beside them, so a run gets perhaps a minute longer.
- timbuktu finds a failure on macOS only after the merge → the release waits for it.
- podcast-creator's tests have never run on macOS in CI → try them on the branch before its pull request is merged.
- yarkie and music-tools have a template in lower case. Beside the shared one the two would be one file on a Mac → the pull request that brings the template removes the old one first.

## Migration Plan

1. This change is applied here with `ci-go.yml`, the settings module and the template. `ci.yml` and `quality-check.yml` stay, and `infra/main.tf` no longer names their checks.
2. After the merge, Terraform makes `main` wait for `Go checks`. A second pull request deletes the two old workflows.
3. `ci-python.yml`, `ci-javascript.yml` and `ci-swift.yml` go on the branches in miyagi, anklipper and luthor that already hold the release workflows, to save pull requests.
4. At the rollout, each repository gets its workflow in the same two steps. The old badge jobs go with the old workflows, and the README gets the new line.
5. copier-python-template gives new projects the shared workflow and template, through links as for `mk/`, and the badge's line.
6. The `badges` branches are deleted once no README reads them, after the user agrees.

To go back, restore the old workflow and its names in `infra/main.tf`.

## Open Questions

None.
