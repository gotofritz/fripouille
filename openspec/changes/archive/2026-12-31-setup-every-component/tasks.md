# Tasks

Test first (see the `tdd` skill).

## 1. The planner (`internal/setup`)

- [x] 1.1 Several components in one commit: files, `synced` entries and starters of each
- [x] 1.2 Outer folders first, and a unit that an outer one gets is left out of the inner one
- [x] 1.3 `not_needed` is read for each component, and an unticked repository records each unit under its own
- [x] 1.4 Dependabot's block is worked out after all components
- [x] 1.5 Every repository, with `MakeAll`: nothing to add only when no component lacks a unit
- [x] 1.6 Make: `Makefile` starters only where there is code, or where `--component` says, and includes from the folders above

## 2. What the user sees (`internal/cli`, `internal/setup`)

- [x] 2.1 The component in the list, the question and the description, when it is not `.`
- [x] 2.2 The branch's name, with and without `--component`
- [x] 2.3 The help of the command and of `--component`

## 3. Integration

- [x] 3.1 On copies of all repositories: set up everywhere, then `frip status --make --tooling` lists no missing unit
- [x] 3.2 User guide, glossary if a term changes, the Architecture section
- [x] 3.3 `make qa`

## Workflow follow-up

- Archive the change in the same pull request, then mark it ready.
- After the release: `frip setup tooling --pr` in the root, for `yarkie` and `nutrisho`.
