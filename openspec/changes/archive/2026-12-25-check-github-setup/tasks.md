# Tasks

Every Go task is test first (`red -> green -> refactor`, see the `tdd` skill).

## 1. Asking GitHub

- [x] 1.1 Add `internal/ghx`: variable names, secret names and the last push run of a workflow, through `gh api`, with a timeout and no prompts; verify against a fake `gh`, including missing, signed out, offline, refused and slow, and that a variable's value is dropped
- [x] 1.2 Let a strand state what a unit needs on GitHub, and state it for `github/settings`; verify the Names used by the workflow scenario against the real workflow file

## 2. Status

- [x] 2.1 Check the instances that have the unit, at the same time, and give each a setup state; verify the GitHub setup check and Setup states scenarios
- [x] 2.2 Report what cannot be checked as `unchecked`, with one warning for a shared cause; verify the Setup that cannot be checked scenarios
- [x] 2.3 Add `setup` to the verbose report and its issues to the summary; verify with a test of the YAML, and the Variable value and Another strand only scenarios with CLI tests

## 3. Whole change

- [x] 3.1 Update `docs/user-guide.md` (the network promise, what frip expects, status, GitHub settings), `docs/glossary.md` and `AGENTS.md` Architecture; correct the `frip doctor` example, which still lists only make; verify with a search that nothing else says frip never uses the network
- [x] 3.2 Run `make qa`, then the built binary with a fake `gh` in each state; verify the issues read as in the proposal

## Workflow follow-up

- Archive the change (`/openspec-archive-change`) in the same PR, then mark the PR ready for review.
- Ask the user to run `frip status` with their own `gh`: this check cannot be tried from a cloud session, whose proxy refuses the variables and secrets requests.
