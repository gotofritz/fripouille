# Tasks

Test first (see the `tdd` skill).

## 1. The planner (`internal/setup`)

- [ ] 1.1 Several components in one commit: files, `synced` entries and starters of each
- [ ] 1.2 Outer folders first, and a unit that an outer one gets is left out of the inner one
- [ ] 1.3 `not_needed` is read for each component, and an unticked repository records each unit under its own
- [ ] 1.4 Dependabot's block is worked out after all components
- [ ] 1.5 Every repository, with `MakeAll`: nothing to add only when no component lacks a unit
- [ ] 1.6 Make: `Makefile` starters only where there is code, or where `--component` says, and includes from the folders above

## 2. What the user sees (`internal/cli`, `internal/setup`)

- [ ] 2.1 The component in the list, the question and the description, when it is not `.`
- [ ] 2.2 The branch's name, with and without `--component`
- [ ] 2.3 The help of the command and of `--component`

## 3. Integration

- [ ] 3.1 On copies of all repositories: set up everywhere, then `frip status --make --tooling` lists no missing unit
- [ ] 3.2 User guide, glossary if a term changes, the Architecture section
- [ ] 3.3 `make qa`

## Workflow follow-up

- Archive the change in the same pull request, then mark it ready.
- After the release: `frip setup tooling --pr` in the root, for `yarkie` and `nutrisho`.
