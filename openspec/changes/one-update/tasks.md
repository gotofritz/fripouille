Each behaviour starts with a failing test, named after its scenario. "Verified by" names the tests, run with `make test ARGS="./internal/<package>"`.

## 1. Updating and adding in one plan

- [ ] 1.1 Move the file planner from `internal/setup` to where `internal/update` and `internal/newrepo` can use it, reading from a commit only; verified by its tests, moved with it
- [ ] 1.2 `update.Make` plans the missing units on top of the merged ones, in one commit, with units that others call for; verified by tests in `internal/update` for "Units added" and "Units updated"
- [ ] 1.3 First files, files not recorded, and the order of the components; verified by tests for those three requirements
- [ ] 1.4 Leave out `github/settings` where it is not recorded, and name `frip provision`; verified by a test with no HCP Terraform client at all
- [ ] 1.5 Dependabot's block last, for the files as they will be; verified by tests for "Update of a computed block"
- [ ] 1.6 Limit the plan to a strand, a unit or a component, with the refusals; verified by tests for "Part of an update" and "Refused updates"
- [ ] 1.7 Subject and description of the commit and pull request; when it stays open; verified by tests for those requirements

## 2. Choosing

- [ ] 2.1 One list with a checkbox for each unit or document to add, by repository and component; verified by tests in `internal/cli` for "Choosing what is added" and "Ticking and unticking"
- [ ] 2.2 Unticked rows go to `not_needed`, in the same commit; verified by tests for "Unticked means not needed"
- [ ] 2.3 The `frip update` command: arguments, `--component`, help, plan and question; verified by command tests, with and without a terminal

## 3. frip provision

- [ ] 3.1 `internal/provision` with the steps outside the repository, moved from `internal/setup`; verified by their tests, moved with them
- [ ] 3.2 The settings unit and its first files on a branch or in a pull request; verified by tests for "Where the settings files go", "Settings files as a pull request" and "Settings files that are not recorded"
- [ ] 3.3 The `frip provision` command with `--renew`, `--org`, `--workspace`, `--pr` and `--yes`, and its refusals; verified by command tests

## 4. Removing frip setup

- [ ] 4.1 Delete the command and `internal/setup`; verified by `grep -rn "frip setup\|frip/setup" internal cmd` finding nothing
- [ ] 4.2 `frip new` ends with `frip provision`, and every message, hint and open-pull-request check names the new commands and branches; verified by their tests
- [ ] 4.3 `.agents/rules/common.md`, the user guide, the glossary and `AGENTS.md`; verified by the same search, outside the archive and the changelog

## 5. Checks

- [ ] 5.1 Every scenario of this change has a test; verified by going through the list
- [ ] 5.2 Try it with copies of the real repositories: one that lacks units and is behind, all of them from the root, and a new one; verified by `frip status` after the merge
- [ ] 5.3 `make qa` passes; verified by its exit status

## Workflow follow-up

- Archive the change in the same pull request, then mark it ready for review.
