# Tasks

Test first (see the `tdd` skill).

## 1. The strand (`internal/strand`)

- [x] 1.1 The files of the tooling strand, and `tooling` in `All()`; tests for each file name and that no path belongs to two strands
- [x] 1.2 The table of units, with the language each is for: `Units`, `UnitNames`, `Main`, `NotUnit` and `Expected`; tests for a component in each language and in none
- [x] 1.3 Ruff's wiring: `Gaps` and `Starters`, from `.ruff.toml`, `ruff.toml` and `pyproject.toml`; table tests for each scenario of "Shared ruff settings that are not used" and "Ruff starter"

## 2. Status

- [x] 2.1 Missing units also for a component with no file of the strand; tests with settings only in `pyproject.toml`
- [x] 2.2 Wiring checked in every component, with paths from the instance's top folder; a test with the component `server`, and the agents tests unchanged

## 3. Setup, adopt and update

- [x] 3.1 `frip setup tooling` in one component, with the starter or the line to add, also in the pull request's text; tests for each scenario, and the make tests unchanged
- [x] 3.2 Replace and record a tooling unit that is there and not recorded; a test with another `.golangci.yml`
- [x] 3.3 Adopt and update a unit in a component's folder; tests that the store has `units/tooling/ruff/1/ruff.shared.toml` and that `server/ruff.shared.toml` is updated
- [x] 3.4 User guide: the strand, what goes in `.ruff.toml`, moving a repository over; glossary: strand, unit and starter; Architecture in `AGENTS.md`. Check each command shown against the built `frip`

## 4. The first files

- [x] 4.1 `.golangci.yml` with the linters in the design, naming no repository; `make lint` passes
- [x] 4.2 `check-shared-files.sh` says where a repository's own tool settings go; its test and `TestSharedFilesHook_knowsEveryUnit` cover both units. The hook is part of `agents/common`, so its text changes in a pull request of its own, #93

## 5. Integration

- [x] 5.1 `make qa`, and `frip status --tooling` on a copy of the repositories gives the units listed in the design as missing or not recorded

## Workflow follow-up

- Archive the change in the same pull request, then mark it ready.
- After the merge: the migration plan in the design.
