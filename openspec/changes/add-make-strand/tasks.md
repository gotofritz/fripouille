# Tasks

Every task is test first (`red -> green -> refactor`, see the `tdd`
skill). A task is done when its tests pass with `make test ARGS=<pkg>`.
Apply after `add-stack-detection` and `rename-survey-to-discover` are
archived.

## 1. Strand framework (`internal/strand`)

- [ ] 1.1 Define `Strand`, the optional `DirReporter` and `All()` returning a fresh, name-sorted slice; verify tests for the order and that mutating a returned slice does not affect the next call

## 2. Make strand (`internal/strand/make`)

- [ ] 2.1 Implement `Includes` for `Makefile`, `makefile`, `GNUmakefile` and `*.mk`, and register it in `All()`; verify a table test covers every `strand-make` path scenario

## 3. Fingerprint (`internal/fingerprint`)

- [ ] 3.1 Hash streamed content with CRLF->LF normalisation, formatted as `sha256:` plus 16 hex characters; verify tests for identical, different and CRLF-only-different inputs

## 4. Git dates (`internal/gitx`)

- [ ] 4.1 Add last-commit dates per path from one chunked `git log` (untracked paths empty, timeout gives empty dates and a warning); verify tests with fixed commit dates, an untracked file and more than 200 paths

## 5. Status (orchestrator and report)

- [ ] 5.1 Select instances (projects with `.fripouille.yml`, or the current one when run inside it); verify the Status scope scenarios
- [ ] 5.2 Take each instance's file list (git, or the fallback walk), offer files to selected strands and assign each to its nearest component; verify the dependency-folder, nested-repo and file-in-a-component scenarios
- [ ] 5.3 Fill `by_instance` strand data (files per component, dates, fingerprints, strand `last_commit`, `null` when absent); verify each Strand files by component scenario, including no git
- [ ] 5.4 Build `by_strand` per strand and component function (variants grouped and ordered, `without`); verify the Like compared with like, Diverging copies and Instances without the strand scenarios
- [ ] 5.5 Add YAML and JSON golden files and a read-only snapshot test (tree and hub unchanged); verify a secret inside a Makefile never appears in stdout or stderr

## 6. CLI (`internal/cli`)

- [ ] 6.1 Add `frip status` with `--root`, `--format` and one bool flag per strand from `strand.All()`; verify tests for `--make`, no flag, and that strand names do not clash with other flags

## 7. Docs and integration

- [ ] 7.1 Update the `AGENTS.md` Architecture section (strand packages, status, how to add a strand) and `README.md`; verify both match the code
- [ ] 7.2 Run `make check-ci` and verify it passes

## Workflow follow-up

- Archive the change (`/openspec-archive-change`) in the same PR, then mark the PR ready for review.
