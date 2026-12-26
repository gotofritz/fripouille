# Tasks

Each task starts with its failing tests.

## 1. Shared code

- [x] 1.1 Move opening, branch numbering and merging from `internal/update` to `internal/pulls`; verify that the update tests pass with no change in what they expect
- [x] 1.2 Let `scan` locate an instance at a commit, and the setup planner read from it; verify the scenarios "Local copy is behind", "Work in progress" and "Not registered on GitHub"

## 2. setup

- [x] 2.1 Push the setup and open its pull request, with its title and description; verify the scenarios of "Setup as a pull request" and "What the setup's pull request says"
- [x] 2.2 Decide what merges by itself; verify the scenarios of "Merging a setup"
- [x] 2.3 Skip a repository with an open frip pull request, in `setup` and in `update`; verify the scenarios of "One open setup at a time" and "One open update at a time"
- [x] 2.4 Plan every instance, skipping those that need the user; verify the scenarios of "Setup of every repository" and "Repositories left out"

## 3. The command

- [x] 3.1 Add `--pr` and `--all`, with one question after all the plans; verify the scenarios of "Setup confirmation" and "Failures while setting up with pull requests"

## 4. Docs

- [x] 4.1 Update the user guide (`frip setup`, onboarding, GitHub settings), the glossary if a term is new, and the Architecture section of `AGENTS.md`
- [x] 4.2 Run `make qa`

Then archive the change in the same PR and mark it ready.
