# Tasks

## 1. The strand and its units

- [x] 1.1 The strand `docs` with the units `contributing` and `license`, for the whole repository; tests for the files, the units and the flag
- [x] 1.2 Missing units, with any licence file counting as one; a test for each name a licence can have
- [x] 1.3 A licence that is not recorded is left alone by `status`, `setup` and `update`; a test for each command

## 2. Documents

- [x] 2.1 Required documents in `status`, by whether there is code; a test for each scenario, with badges and HTML images
- [x] 2.2 Their keys under `not_needed`; tests in `status` and `setup`, and the tests of make's required targets unchanged
- [x] 2.3 Links the README lacks, and documents still to be written; a test for each scenario

## 3. Setup, adopt and update

- [x] 3.1 The three starters; a test that sets up an empty Go repository, and one that `status` then names only what the user has to write
- [x] 3.2 Links to add to a README that is there, printed and in the pull request's text; a test for both
- [x] 3.3 Replace and record a `CONTRIBUTING.md` that is there, and say where its own parts go; a test for each scenario
- [x] 3.4 Adopt and update both units; tests that the store has `units/docs/contributing/1/CONTRIBUTING.md`
- [x] 3.5 User guide, glossary (strand, unit, required document, starter) and Architecture in `AGENTS.md`; check each command shown against the built `frip`

## 4. fripouille's own documents

- [x] 4.1 `CONTRIBUTING.md` with the text in the design; its setup steps and commit rules in `docs/developer-guide.md`, with nothing lost, checked against the old file
- [x] 4.2 `README.md` in the new shape, with a picture of the terminal; what it says about installing in the user guide. `frip status --docs` has no issue for fripouille
- [x] 4.3 `check-shared-files.sh` knows both units; its test and `TestSharedFilesHook_knowsEveryUnit` pass

## 5. Integration

- [x] 5.1 `make qa`, and `frip status --docs` on a copy of the 15 repositories reports what the table in the design says

## Workflow follow-up

- Archive the change in the same pull request, then mark it ready.
- After the merge: the migration plan in the design.
