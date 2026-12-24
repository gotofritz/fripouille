# Tasks

Every task is test first (`red -> green -> refactor`, see the `tdd`
skill). A task is done when its tests pass with `make test ARGS=<pkg>`.

## 1. Rules and component finder (`internal/stack`)

- [x] 1.1 Add the language, tool and function rule tables (fresh slices, no globals) with the manifest set; verify a table test covers every marker in the `stack` spec
- [x] 1.2 Find components from a path list to `max_depth`, with directory markers and Terraform modules folded in; verify tests for the Components, Manifests and Terraform module scenarios
- [x] 1.3 Fill languages, tools, detected function (first match wins) and evidence per component; verify tests for every Languages, Tools, Detected function and Evidence scenario

## 1b. File lists (`internal/gitx`, `internal/survey`)

- [x] 1.4 Add a read-only `gitx` query for `ls-files --cached --others --exclude-standard`, dropping nested-repo and gitlink entries; verify tests for a gitignored folder, an untracked file and a nested repository
- [x] 1.5 Add the no-git fallback walk with the fixed skip list, and drop hidden folders and `ignore` matches from both lists (fall back to the walk with a warning on git timeout); verify the Files considered and Files considered without git scenarios

## 2. Instance file (`internal/instance`)

- [x] 2.1 Read `.fripouille.yml` `components` strictly, returning warnings for unreadable files, bad YAML, unknown keys, unknown function names and paths leaving the project; verify a test per Invalid instance file scenario

## 3. Survey and report (`internal/survey`, `internal/report`)

- [x] 3.1 Add the component model to the report (sorted lists, `[]` for empty) and extend the YAML and JSON golden files; verify golden tests pass
- [x] 3.2 Merge detection and declarations per project (declared wins, declared-only components have `exists: false`, warnings to the result); verify tests for Declared function scenarios and the yarkie-shaped fixture from the survey delta
- [x] 3.3 Verify the read-only snapshot test still passes with components, and that a project without manifests has `components: {}`

## 4. Docs and integration

- [x] 4.1 Update `AGENTS.md` Architecture (`stack`, `instance`) and `README.md` (components in the example report, `.fripouille.yml`); verify both match the code
- [x] 4.2 Run `make check-ci` and verify it passes

## Workflow follow-up

- Archive the change (`/openspec-archive-change`) in the same PR, then mark the PR ready for review.
