# Tasks

Every Go task is test first (`red -> green -> refactor`, see the `tdd` skill).

## 1. Units that belong to the whole repository

- [x] 1.1 Give `strand.Unit` its base folder and the paths to check for uncommitted files, and move make onto it; verify that the existing strand, adopt, update and status tests pass unchanged
- [x] 1.2 Add the github strand: its files, its one unit and when that is expected; verify with table tests for the GitHub files, settings unit, Missing settings unit and Unit identity scenarios

## 2. Status

- [ ] 2.1 Report a unit of the whole repository under component `.`, also when `.` is not a component; verify the Unit versions in status, Missing settings unit and Files are only read scenarios
- [x] 2.2 Rename `includes` and `missing_includes` to `units` and `missing_units`, and say `unit` in the summary's issues; verify with the golden files and a search that no code or guide still uses the old keys
- [ ] 2.3 Add `--github` and describe the strand in the status section of `docs/user-guide.md`; verify the GitHub strand flag scenario with a CLI test

- [ ] 2.4 Read `not_needed` from `.fripouille.yml`, leave those units out of `missing_units` and the issues, list them in the verbose report, and warn about unknown and present ones; verify the Units a repository does not need, Units not needed in status and Missing shared includes scenarios, and that `adopt` and `update` keep the entries when they write the file
- [ ] 2.5 Describe `not_needed` in the instance file section of `docs/user-guide.md` and in `docs/glossary.md`; verify that the documented example gives the documented report

## 3. Adopt

- [ ] 3.1 Adopt the unit from any folder of the instance, refuse another `--component`, and word the errors for units that are not includes; verify the Adopt a unit of the whole repository, Only committed content and Version content scenarios, including a new uncommitted file in the module
- [ ] 3.2 Update the command's help and the adopt section of `docs/user-guide.md`; verify the documented command in a CLI test

## 4. Update

- [ ] 4.1 Merge the unit at its paths from the instance's top folder; verify the Update of the settings unit and Include removed locally scenarios, and that `infra/main.tf` never appears in a plan

## 5. fripouille's own infra/

- [ ] 5.1 Change the module as in the design's table and drop `visibility` from `main.tf`; verify with `terraform fmt -check`, `terraform validate`, and a one-off `terraform test` with a mocked provider that a private repository fails the plan and a public one does not
- [ ] 5.2 Make `infra/README.md` and the comments in the unit's files name no repository; verify with a search for repository names in the unit's files
- [ ] 5.3 Check that the lock file has checksums for macOS (arm64) and Linux (amd64); verify by running `terraform providers lock` for both and finding no change left to commit
- [ ] 5.4 Read the pull request's plan; verify that it changes only the squash title, secret scanning and push protection, and destroys nothing

## 6. Whole change

- [ ] 6.1 Add the unit's rules to `docs/user-guide.md` (own files, public repositories only, how to move a repository), the terms to `docs/glossary.md`, and the strand to `AGENTS.md` Architecture and `README.md`; verify that none still says make is the only strand
- [ ] 6.2 Run `make qa`, then adopt and update the unit between two scratch repositories with the built binary; verify that both work end to end

## Workflow follow-up

- Archive the change (`/openspec-archive-change`) in the same PR, then mark the PR ready for review.
- After the merge, run `frip adopt github settings` in fripouille, and add `not_needed` to events-calendar and podcast-creator.
