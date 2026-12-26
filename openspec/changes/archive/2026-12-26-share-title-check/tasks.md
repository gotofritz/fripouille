# Tasks

Each task starts with its failing tests.

## 1. The strand

- [x] 1.1 Turn the github strand's constants into a table of units and add `pr-title`; verify the scenarios of "pr-title unit", "Missing github units" and "Unit identity"
- [x] 1.2 Verify, with no change expected in `adopt`, `status` and `update`, the scenarios "Title check" and "Not a unit" of `adopt`, and "Repository without the settings" and "Update" of `strand-github`

## 2. setup

- [x] 2.1 Do the steps outside the repository and the starters only when the settings are to be set up, and leave out a unit that is not needed or not in the store with a note; verify the scenarios of "Needs outside the repository", "Setup refusals", "Refusals for the settings" and "Unit the store lacks"
- [x] 2.2 Replace and record a github unit that is there but not recorded; verify the scenarios of "Files that are not recorded", and "Unit not recorded" for make
- [x] 2.3 Take an optional unit on the command line, for one instance and for all; verify "One unit", "Unknown unit" and the scenarios of "Repositories left out"
- [x] 2.4 Update the user guide (`frip setup`, `frip adopt`, GitHub settings, the rollout of a new unit) and the Architecture section of `AGENTS.md`; verify that every command in the guide's new text runs in a test repository

## 3. The workflow

- [x] 3.1 Add `.github/workflows/pr-title.yml` to fripouille, and name it in `AGENTS.md` as a shared unit that names no repository; verify that commitizen accepts and refuses sample titles, and that the check passes on this pull request
- [x] 3.2 Run `make qa`

## 4. Choosing the repositories

- [ ] 4.1 Show the list and take the answers; verify the scenarios of "Choosing the repositories" and "Ticking and unticking"
- [ ] 4.2 Skip the list with `--all` and `--yes`; verify "Setting up all without choosing", "Unticking is for one run", "Several repositories" and "Ten lack the unit"
- [ ] 4.3 Mark a repository as not needed and open its pull request; verify "Marking a repository as not needed", "Who writes not_needed" and "Not needed" of "Merging a setup"
- [ ] 4.4 Update the user guide (`frip setup`, setup pull requests, the rollout of a new unit), the command's help and, if the boundaries change, `AGENTS.md`; try the list with the built `frip` in a real terminal session
- [ ] 4.5 Run `make qa`

## Workflow follow-up

- Archive the change in the same PR and mark it ready.
