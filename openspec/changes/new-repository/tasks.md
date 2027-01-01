# Tasks

Test first (see the `tdd` skill). Starts once `component-tags` is merged.

## 1. Pieces

- [x] 1.1 The language, the tags and the name, as pure functions; a test for each scenario
- [x] 1.2 `internal/gitx`: a new repository, a first commit without a parent and its checkout; a test that it refuses a folder that is a repository already
- [x] 1.3 The first manifests, as pure functions; for each language, a test that `stack` detects it from the file, and for Go the owner and version from other repositories
- [x] 1.4 `internal/setup`: every strand for one repository, each on top of the one before, without units that need something on GitHub; a test for each scenario, with and without `--pr`, and the tests of one strand pass unchanged
- [x] 1.5 `frip setup` without a strand in `cli`, with its help

## 2. The repository

- [x] 2.1 The first `.fripouille.yml`, with `not_needed` for what is left out; a test for each scenario
- [x] 2.2 Building in a hidden folder and renaming it; tests that a failure at each step, and an interrupt, leave nothing
- [x] 2.3 The hub entry, with `root_subpath`, and a hub that cannot be written; a test for each

## 3. The command

- [x] 3.1 `frip new <name> <language> [<tag>...]`, `--without` and `--yes`; help that says what it makes and what it leaves alone; tests for each refusal
- [x] 3.2 The questions, and the checkbox list for units; tests that `frip setup --pr` shows what it did before
- [x] 3.3 Notes and next steps; a test that nothing uses the network

## 4. Integration

- [x] 4.1 End to end for `go cli`, `python django htmx` and `none`: one commit, no changes, and no unit missing in `frip status` but `github/settings`
- [x] 4.2 By hand, on copies with the real units: a new repository, a small Go and a small Python program put in, and `make qa` passes
- [x] 4.3 User guide (the how-to with the text for the agent, and the command), glossary (starter), Architecture in `AGENTS.md`; check each command shown against the built `frip`
- [x] 4.4 `make qa`

## Workflow follow-up

- Archive the change in the same pull request, then mark it ready.
- After the merge: the migration plan in the design.
