# Tasks

Every task is test first (`red -> green -> refactor`, see the `tdd` skill).

## 1. Units in the make strand (`internal/strand`)

- [x] 1.1 Find shared includes and their helper files in a component's file list, and key them `make/<name>`; verify with table tests for the Shared includes and Unit identity scenarios
- [x] 1.2 Tell a target line without a recipe from a definition with one; verify with table tests, including a recipe on the same line (`qa: ; cmd`), a recipe after a blank line and an empty recipe
- [x] 1.3 Say which includes a component's languages and files call for; verify the Missing shared includes scenarios at strand level

## 2. Versions with several files (`internal/store`, `internal/fingerprint`, `internal/instance`)

- [x] 2.1 Fingerprint a set of files by path and content; verify the Unit fingerprint scenarios, and that moving content between two files changes the result
- [x] 2.2 Save and read a version as a folder; verify the Version content scenarios, and that a failed commit leaves no folder behind
- [x] 2.3 Warn about and ignore a `synced` key that is not a unit; verify the Synced provenance scenarios, and that a hub with old target units still loads

## 3. Adopt (`internal/adopt`, `internal/cli`)

- [x] 3.1 Adopt an include with its helper files from committed content; verify the Adopt a shared include, Only units can be adopted and Only committed content scenarios
- [x] 3.2 Keep the linear history and same-content rules on the new unit; verify those scenarios
- [x] 3.3 Update the command's help, example and messages, and the adopt section of `README.md`; verify with the CLI tests

## 4. Status (`internal/status`)

- [x] 4.1 Report includes with unit, fingerprint and version state, and drop units from targets; verify the Unit versions in status scenarios and the YAML and JSON golden files
- [x] 4.2 Report the `shared` kind and overrides, and leave out additions; verify the Targets of a component, Targets from a shared include and Required targets scenarios
- [x] 4.3 Report missing includes; verify the Missing shared includes scenarios
- [x] 4.4 Update the status section of `README.md`, `docs/glossary.md` (unit, shared include, override, adopt) and `AGENTS.md` Architecture; verify none of them still calls a target a unit

## 5. fripouille's own Makefile

- [x] 5.1 Record `make -n` for every target, split the Makefile into `mk/common.mk`, `mk/go.mk` and `mk/go/`, and compare; verify every target prints the same commands apart from the script paths and `help`'s file list
- [x] 5.2 Split `test-cov` out of `check-ci`, make the gate `lint build test-cov` with no recipe, and remove `check` and `coverage`; verify that the gate still fails under the coverage minimum and leaves the working tree unchanged
- [x] 5.3 Rename `check-ci` to `qa` everywhere it is mentioned outside `openspec/changes/archive/`, and point CI at the moved scripts; verify with a search and a green CI run
- [x] 5.4 Describe the layout and the rules for an include in `README.md`; verify that `help`, `lint`, `test` and `qa` run with GNU make 3.81, or say in the PR that this was not possible
- [x] 5.5 Run `make qa` and verify it passes

## Workflow follow-up

- Archive the change (`/openspec-archive-change`) in the same PR, then mark the PR ready for review.
- After the merge, run `frip adopt make common` and `frip adopt make go` in fripouille.
