# Tasks

Each task starts with its failing tests.

## 1. The strand

- [ ] 1.1 Find macOS jobs in workflow texts; verify the scenarios of "Repositories with a macOS job"
- [ ] 1.2 Add `retry` to the table of github units, expected only with a macOS job; verify "retry unit" and "Unit identity"
- [ ] 1.3 Give the answer from `status` and `setup`, from the folder and with `--pr`; verify "Missing retry" and "Retry without a macOS job"

## 2. The workflow

- [ ] 2.1 Bring luthor's script and its test to `.github/scripts/`, and run the test in `ci.yml`; verify the scenarios of "What the retry workflow does"
- [ ] 2.2 Add `retry.yml`, with its actions named by commit and no repository named

## 3. Documents

- [ ] 3.1 User guide (the shared workflows, and the names `CI` and `Release`) and AGENTS.md
- [ ] 3.2 Run `make qa`

## Workflow follow-up

- Archive the change in the same PR and mark it ready.
- After the merge: adopt in fripouille, set up luthor and timbuktu, and take luthor's old script, its test and its line in the `Makefile` out.
