# Tasks

Test first (see the `tdd` skill).

## 1. The block (`internal/strand`)

- [x] 1.1 The entries for a repository's files, as a pure function: ecosystems, folders, order
- [x] 1.2 What came from frip is left out, except where it started; no entry without a file
- [x] 1.3 The repository's own entries win; tests with the six files there are today

## 2. The commands

- [x] 2.1 `status`: missing, out of date, broken markers; where each unit started, from the hub
- [x] 2.2 `setup`: the block in a file that is there, a new file, and the entries to delete
- [x] 2.3 `update`: writing the block again, locally and with `--pr`
- [x] 2.4 `adopt` refuses it and says why
- [x] 2.5 The file moves from the github strand to the tooling strand

## 3. Integration

- [x] 3.1 fripouille's own file
- [x] 3.2 `check-shared-files.sh` and its tests
- [x] 3.3 On copies of all repositories: set up, add a shared workflow, update. Check each file against the JSON schema for Dependabot
- [x] 3.4 User guide, glossary, the Architecture section
- [x] 3.5 `make qa`

## Workflow follow-up

- Archive the change in the same pull request, then mark it ready.
- After the merge: the migration plan in the design.
