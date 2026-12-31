# Tasks

## 1. Units

- [x] 1.1 Test and add a functions column to the table in `internal/strand/github.go`
- [x] 1.2 Test and add the rows `release-swift`, `release-python` and `release-extension`, with a test for each scenario about who should have them and which files they hold

## 2. Reminder

- [x] 2.1 Test and add the files of the units to `.claude/hooks/check-shared-files.sh`

## 3. Workflows

- [x] 3.1 Write `release-python.sh` and its test, with a fake `gh`, for the scenarios of "What release-python publishes", and the workflow around it
- [x] 3.2 Test `make release` in `mk/python.mk` in a throwaway repository (with GNU make 4: 3.81 could not be downloaded; the recipe uses nothing newer)
- [x] 3.3 Write `release-swift.yml` from luthor's and `release-extension.yml` from anklipper's, and check with a search that none names a repository
- [x] 3.4 Run `actionlint` on the three

## 4. Finish

- [x] 4.1 Update `docs/user-guide.md` (the table of github units, what each expects of a repository) and `AGENTS.md`
- [x] 4.2 Run `make qa`

## Workflow follow-up

- After the merge: the steps of the migration plan in `design.md`. The files of part 3 go to luthor, miyagi and anklipper in those pull requests, not in this one
