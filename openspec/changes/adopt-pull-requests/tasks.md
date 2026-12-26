# Tasks

Each task starts with its failing tests.

## 1. Several units

- [ ] 1.1 Split `adopt.Run` into a plan and its application, with no change in behaviour; verify that the existing tests pass with no change in what they expect
- [ ] 1.2 Plan several units and write them in one store commit; verify the scenarios of "Several units at once"
- [ ] 1.3 Take keys as arguments in `internal/cli/adopt.go`; verify the scenarios "Two strands" and "Mixed forms"

## 2. Pull requests

- [ ] 2.1 Plan from the default branch on GitHub, through `pulls.Find` and `scan.LocateAt`; verify the scenarios of "Adopting from GitHub's default branch" and "Local copy that differs"
- [ ] 2.2 Commit to the store, then open the pull request; verify the scenarios of "The adopt pull request", "Merging an adopt pull request" and "Failures after the version is saved"
- [ ] 2.3 Add the `frip/adopt-` prefix to those `pulls.Find` looks for; verify the scenarios of "One open pull request at a time" in `adopt`, "Adopt still open" in `update` and in `setup`

## 3. The command

- [ ] 3.1 Add `--pr` and `--yes`, with the plan, the question and the outcome; verify the scenarios of "One question before adopting with a pull request" and "What an adopt pull request needs"

## 4. Docs

- [ ] 4.1 Update the user guide ("Improve something once and copy it everywhere", "Pull requests", `frip adopt`, GitHub settings), the glossary, and the Architecture section of `AGENTS.md`
- [ ] 4.2 Run `make qa`

Then archive the change in the same PR and mark it ready.
