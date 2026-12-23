# Tasks

Every task is test first (`red → green → refactor`, see the `tdd`
skill). A task is done when its tests pass with `make test ARGS=<pkg>`.

## 1. Setup

- [x] 1.1 Add `go.yaml.in/yaml/v3` to `go.mod` and verify `go mod tidy` and `make build` succeed

## 2. Config (`internal/config`)

- [x] 2.1 Resolve the default path from `XDG_CONFIG_HOME` or the home directory and verify table tests for set, unset and empty `XDG_CONFIG_HOME` pass
- [x] 2.2 Load the file: a missing default gives defaults, and a missing explicit file errors naming it; verify tests for both pass
- [x] 2.3 Decode strictly and validate (`max_depth` ≥ 0, unknown keys rejected, defaults applied); verify tests for each `config` spec scenario pass

- [x] 2.4 Add optional `root` (`~/` from home, relative from the config file's folder) and use it when `--root` is not given; verify tests for the new `config` and `survey` root scenarios pass
- [x] 2.5 Move the settings from a `survey` section to the top level, shared by all commands; verify the config tests use top-level keys and pass

## 3. Ignore patterns (`internal/ignore`)

- [x] 3.1 Implement the documented gitignore subset (comments, `!`, trailing `/`, anchoring, `*`, `?`, `[...]`, `**`) and verify a table test with one case per rule passes
- [x] 3.2 Document the supported subset in the package doc comment and verify `go doc ./internal/ignore` shows it

## 4. Git access (`internal/gitx`)

- [x] 4.1 Build the runner (`exec.CommandContext` with no shell, fixed `-c` overrides, environment, 10s timeout, cancellation) and verify a test asserts the exact arguments and env
- [x] 4.2 Add branch, head and origin queries, plus GitHub `owner/repo` parsing for HTTPS, SCP-style and `ssh://` URLs; verify tests on temp repos and a URL table pass
- [x] 4.3 Detect a missing `git` binary once and verify a test with an empty `PATH` returns the no-git state instead of an error

## 5. Discovery (`internal/discover`)

- [x] 5.1 Find project roots by `.git`: depth limit, no descent into matches, siblings still searched, symlinks and hidden dirs skipped; verify tests for each matching `survey` scenario pass
- [x] 5.2 Find project roots by `root_subpath`, including matches without `.git` flagged for a warning; verify tests for the worktree and several-projects scenarios pass
- [x] 5.3 Handle a survey root that is itself a project, apply ignore patterns, list skipped children with reasons, and derive project names; verify tests for each of those scenarios pass

## 6. Report (`internal/report`)

- [x] 6.1 Define the report model (`surveyed_at`, `root`, `skipped`, `by_project` with git facts and an empty `strands` map) and verify a test builds one from fixed data
- [x] 6.2 Render YAML and JSON and reject other formats; verify golden-file tests for both and an error test for `xml`

## 7. Survey (`internal/survey`)

- [x] 7.1 Combine config, discovery and git facts into a report, with warnings collected for the CLI; verify a fixture test with plain and worktree layouts passes
- [x] 7.2 Add the read-only test (file contents, modes, mtimes and git refs unchanged; a Makefile default target is not run) and verify it passes
- [x] 7.3 Add the no-git run and verify the report lists projects with empty git facts and exactly one warning

## 8. CLI (`internal/cli`)

- [x] 8.1 Add the `survey` command with `--root`, `--config` and `--format`, validating format and root before any work; verify cobra tests for flags, errors and exit codes pass
- [x] 8.2 Send the report to stdout and warnings to stderr; verify a test captures both streams separately

## 9. Docs and integration

- [x] 9.1 Update the `AGENTS.md` Architecture section with the new packages; verify it matches the package tree
- [x] 9.2 Document `frip survey` and the config file in `README.md` with a runnable example; verify the example runs as written on a temp tree
- [x] 9.3 Run `make check-ci` (fmt, vet, lint, tests, coverage ≥ 85% per package) and verify it passes

## Workflow follow-up

- Archive the change (`/openspec-archive-change`) in the same PR, then mark the PR ready for review.
