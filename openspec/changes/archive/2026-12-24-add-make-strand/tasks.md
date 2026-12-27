# Tasks

Every task is test first (`red -> green -> refactor`, see the `tdd`
skill). A task is done when its tests pass with `make test ARGS=<pkg>`.
Apply after `add-stack-detection` and `rename-survey-to-discover` are
archived.

## 1. Strand framework (`internal/strand`)

- [x] 1.1 Define `Strand`, the optional `Itemizer` and `Requirer`, and `All()` returning a fresh, name-sorted slice; verify tests for the order and that mutating a returned slice does not affect the next call

## 2. Make strand (`internal/strand/make.go`)

- [x] 2.1 Implement `Includes` for `Makefile`, `makefile`, `GNUmakefile` and `*.mk`, and register it in `All()`; verify a table test covers every `strand-make` path scenario
- [x] 2.2 Parse targets (rule names, recipe, comments, `##` help; no special or pattern rules, no assignments) and fingerprint each; verify the Targets in one file, Special and pattern rules and Same target, different files scenarios
- [x] 2.3 Add the required-targets table (`help`, `qa`, `lint`, `test` everywhere; `install` for go, rust, swift) and matching by language and function; verify the Missing required target, Language-specific target and Local target scenarios

## 3. Fingerprint (`internal/fingerprint`)

- [x] 3.1 Hash content with CRLF->LF normalisation, formatted as `sha256:` plus 16 hex characters; verify tests for identical, different and CRLF-only-different inputs

## 4. Git dates (`internal/gitx`)

- [x] 4.1 Add last-commit dates per path from one chunked `git log` (untracked paths empty, timeout gives empty dates and a warning); verify tests with fixed commit dates, an untracked file and more than 200 paths

## 5. Status (orchestrator and report)

- [x] 5.1 Select instances (projects with `.fripouille.yml`, or the current one when run inside it); verify the Status scope scenarios
- [x] 5.2 Take each instance's file list (git, or the fallback walk), offer files to selected strands and assign each to its nearest component; verify the dependency-folder, nested-repo and file-in-a-component scenarios
- [x] 5.3 Fill `by_instance` strand data (files per component, dates, fingerprints, strand `last_commit`, `null` when absent; targets with kind and fingerprint, gathered across a component's Makefiles with a warning for duplicates; missing required targets); verify each Strand files by component scenario, including no git, and the Targets across includes scenario
- [x] 5.4 Build `by_strand` per strand and `<languages>/<function>` group (file and required-target variants grouped and ordered, missing targets, `without`); verify the Like compared with like, Diverging copies, Instances without the strand and Comparison per language and function scenarios
- [x] 5.5 Add YAML and JSON golden files and a read-only snapshot test (tree and hub unchanged); verify a secret inside a Makefile never appears in stdout or stderr

- [x] 5.6 List each instance's components (languages, function) whether or not a strand has files there; verify the Components without strand files scenario

## 6. CLI (`internal/cli`)

- [x] 6.1 Add `frip status` with `--root`, `--format` and one bool flag per strand from `strand.All()`; verify tests for `--make`, no flag, and that strand names do not clash with other flags

## 7. Docs and integration

- [x] 7.1 Update the `AGENTS.md` Architecture section (strand packages, status, how to add a strand or a required target), `README.md` and `docs/glossary.md` (target, required target, local target); verify all match the code
- [x] 7.2 Run `make check-ci` and verify it passes

## Workflow follow-up

- Archive the change (`/openspec-archive-change`) in the same PR, then mark the PR ready for review.
