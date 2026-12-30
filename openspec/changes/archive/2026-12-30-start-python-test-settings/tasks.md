# Tasks

Test first (see the `tdd` skill).

## 1. The starters (`internal/strand`)

- [x] 1.1 Which of the three tools has settings in a component; a table test with every place in the spec
- [x] 1.2 The three files from `Starters`, only when `ruff` is among the units being added; tests for each scenario. Check with the tools that each accepts its file, and that `toml-sort` leaves it as it is

## 2. Setup

- [x] 2.1 `frip setup tooling` with and without `--pr`: the files are on the branch and not recorded, and the pull request stays open; tests in `internal/setup`

## 3. Documents and integration

- [x] 3.1 User guide: "Tool settings", "Seed a new repository", and how to move settings out of `pyproject.toml`; glossary: starter
- [x] 3.2 On a new Python project: set up, then `make qa` there passes
- [x] 3.3 `make qa`

## Workflow follow-up

- Archive the change in the same pull request, then mark it ready.
- After the merge: the migration plan in the design.
