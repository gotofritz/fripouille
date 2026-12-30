# Tasks

Test first (see the `tdd` skill).

## 1. The units (`internal/strand`)

- [x] 1.1 Units of several files, and units for a function, in the table of `tooling.go`; tests with the two existing units unchanged
- [x] 1.2 The five rows, and the files that are a repository's own; tests for each scenario of "Tooling files", "Tooling units" and "Missing tooling units"

## 2. Wiring

- [x] 2.1 `Gaps` for the five files in the spec; tests for each scenario
- [x] 2.2 `Starters` for each, built from the units the component then has; tests for each scenario
- [x] 2.3 The packages to install and the module type, read from `package.json` as text; tests for each scenario
- [x] 2.4 `frip setup tooling`, `adopt` and `update` with `browser-extension`; tests in `internal/setup`, `internal/adopt` and `internal/update`

## 3. Documents and the hook

- [x] 3.1 `check-shared-files.sh` knows the new units and where a repository's own settings go; its tests and `TestSharedFilesHook_knowsEveryUnit`
- [x] 3.2 User guide: "Tool settings" and "Bring a repository onto the shared tool settings"; glossary: starter. `AGENTS.md`: the Architecture section, and that one repository with code is reason enough for a unit

## 4. Integration

- [x] 4.1 On copies of luthor, anklipper and nutrisho: split, adopt into a scratch store, set up, and compare the settings in force as in the design
- [x] 4.2 `make qa`

## Workflow follow-up

- Archive the change in the same pull request, then mark it ready.
- After the merge: the migration plan in the design.
