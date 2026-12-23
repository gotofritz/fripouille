# Tasks

Every task is test first (`red → green → refactor`, see the `tdd`
skill). A task is done when its tests pass with `make test ARGS=<pkg>`.

## 1. Setup

- [ ] 1.1 Add `go.yaml.in/yaml/v3` to `go.mod` and verify `go mod tidy` and `make build` succeed

## 2. Config (`internal/config`)

- [ ] 2.1 Resolve the default path from `XDG_CONFIG_HOME` or the home directory and verify table tests for set, unset and empty `XDG_CONFIG_HOME` pass
- [ ] 2.2 Load the file: missing default gives defaults, missing explicit file errors naming it; verify tests for both pass
- [ ] 2.3 Decode strictly and validate (`max_depth` ≥ 0, unknown keys rejected, defaults applied); verify tests for each `config` spec scenario pass

## 3. Ignore patterns (`internal/ignore`)

- [ ] 3.1 Implement the documented gitignore subset (comments, `!`, trailing `/`, anchoring, `*`, `?`, `[...]`, `**`) and verify a table test with one case per rule passes
- [ ] 3.2 Document the supported subset in the package doc comment and verify `go doc ./internal/ignore` shows it

## 4. Fingerprint (`internal/fingerprint`)

- [ ] 4.1 Hash streamed content with CRLF→LF normalisation, formatted as `sha256:` plus 16 hex characters; verify tests for identical, different and CRLF-only-different inputs pass

## 5. Git access (`internal/gitx`)

- [ ] 5.1 Build the runner (`exec.CommandContext` with no shell, fixed `-c` overrides, environment, 10s timeout, cancellation) and verify a test asserts the exact arguments and env
- [ ] 5.2 Add branch, head and origin queries, plus GitHub `owner/repo` parsing for HTTPS, SCP-style and `ssh://` URLs; verify tests on temp repos and a URL table pass
- [ ] 5.3 Add last-commit dates per path from one chunked `git log`, with untracked paths left empty; verify a test with fixed commit dates and an untracked file passes
- [ ] 5.4 Detect a missing `git` binary once and verify a test with an empty `PATH` returns the no-git state instead of an error

## 6. Discovery (`internal/discover`)

- [ ] 6.1 Find project roots by `.git`, with depth limit, no descent into matches, siblings still searched, and symlinks and hidden dirs skipped; verify tests for each `survey` discovery scenario pass
- [ ] 6.2 Find project roots by `root_subpath`, including matches without `.git` flagged for a warning; verify tests for the worktree and several-projects scenarios pass
- [ ] 6.3 Handle a survey root that is itself a project, apply ignore patterns, list skipped children with reasons, and derive project names; verify tests for each of those scenarios pass

## 7. Strands (`internal/strand` and sub-packages)

- [ ] 7.1 Define the `Strand` interface, the optional `DirReporter` and `strand.All()` returning a fresh, name-sorted slice; verify a test checks the order and that callers cannot mutate the registry
- [ ] 7.2 Implement the make strand and verify tests for every `strand-make` scenario pass
- [ ] 7.3 Implement the terraform strand, with directory reporting, and verify tests for every `strand-terraform` scenario pass
- [ ] 7.4 Implement the github strand and verify tests for every `strand-github` scenario pass
- [ ] 7.5 Implement the agents strand as a rules table, including exclusions, and verify tests for every `strand-agents` scenario pass, plus one case per vendor in the table

## 8. Report (`internal/report`)

- [ ] 8.1 Define the report model (per-project `strands` key, null for absent strands, sorted lists) and verify a test builds one from fixed data
- [ ] 8.2 Render YAML and JSON and reject other formats; verify golden-file tests for both and an error test for `xml`

## 9. Survey (`internal/survey`)

- [ ] 9.1 Walk each project once, skipping `.git`, nested roots, ignored, symlinked and dependency or cache dirs, and classify files by the selected strands; verify tests for the `Files outside strand scope` scenario pass
- [ ] 9.2 Build `by_project` (git facts, strand files, dates, fingerprints, strand `last_commit`) and verify a fixture test passes
- [ ] 9.3 Build `by_strand` (per-project counts and dates, `without`, path variants grouped by fingerprint) and verify the `tdd` fixture (same in two projects, different in a third) gives two variants
- [ ] 9.4 Add the griot-style fixture (Terraform in `infra/` vs `terraform/github/`) and verify both are found with the right `dirs`
- [ ] 9.5 Add the read-only test (file contents, modes, mtimes and git refs unchanged; a Makefile default target is not run; no file content or secret appears in output) and verify it passes
- [ ] 9.6 Add the no-git fixture run and verify the report has files and fingerprints, empty git facts, and exactly one warning

## 10. CLI (`internal/cli`)

- [ ] 10.1 Add the `survey` command with `--root`, `--config`, the four strand flags and `--format`; validate the format and root before any work; verify cobra tests for flags, errors and exit codes pass
- [ ] 10.2 Send the report to stdout and warnings to stderr; verify a test captures both streams separately

## 11. Docs and integration

- [ ] 11.1 Update the `AGENTS.md` Architecture section with the new packages and the strand concept; verify it matches the package tree
- [ ] 11.2 Document `frip survey` and the config file in `README.md` with a runnable example; verify the example runs as written on a temp tree
- [ ] 11.3 Run `make check-ci` (fmt, vet, lint, tests, coverage ≥ 85% per package) and verify it passes

## Workflow follow-up

- Archive the change (`/openspec-archive-change`) in the same PR, then mark the PR ready for review.
