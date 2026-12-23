# Tasks

Every task is test first (`red → green → refactor`, see the `tdd`
skill). A task is done when its tests pass with `make test ARGS=<pkg>`.
Needs `add-survey-command` built and archived first.

## 1. Strand framework (`internal/strand`)

- [ ] 1.1 Define `Strand`, the optional `DirReporter` and `All()` returning a fresh, name-sorted slice; verify tests for the order and that mutating a returned slice does not affect the next call

## 2. Make strand (`internal/strand/make`)

- [ ] 2.1 Implement `Includes` for `Makefile`, `makefile`, `GNUmakefile` and `*.mk`, and register it in `All()`; verify a table test covers every `strand-make` path scenario

## 3. Fingerprint (`internal/fingerprint`)

- [ ] 3.1 Hash streamed content with CRLF→LF normalisation, formatted as `sha256:` plus 16 hex characters; verify tests for identical, different and CRLF-only-different inputs

## 4. Git dates (`internal/gitx`)

- [ ] 4.1 Add last-commit dates per path from one chunked `git log` (untracked paths empty, timeout gives empty dates and a warning); verify tests with fixed commit dates, an untracked file and more than 200 paths

## 5. Survey and report (`internal/survey`, `internal/report`)

- [ ] 5.1 Walk each project once with the skip rules from the spec, and offer files to selected strands; verify tests for the dependency-folder and nested-repo scenarios
- [ ] 5.2 Fill `strands` per project (files, dates, fingerprints, strand `last_commit`, `null` when absent) and the top-level `strands` list; verify tests for each `Strand files` scenario, including no git
- [ ] 5.3 Build `by_strand` (per-project counts and dates, `without`, path variants grouped and ordered); verify the diverging-Makefiles fixture gives two variants for `Makefile`
- [ ] 5.4 Extend the YAML and JSON golden files with strand data, and verify a secret inside a Makefile never appears in stdout or stderr

## 6. CLI (`internal/cli`)

- [ ] 6.1 Register one bool flag per strand from `strand.All()`, with no flag meaning all strands; verify tests for `--make`, no flag, and that strand names do not clash with existing flags

## 7. Docs and integration

- [ ] 7.1 Update the `AGENTS.md` Architecture section (strand packages, how to add a strand) and the `README.md` survey example; verify both match the code
- [ ] 7.2 Run `make check-ci` and verify it passes

## Workflow follow-up

- Archive the change (`/openspec-archive-change`) in the same PR, then mark the PR ready for review.
