# Tasks

Each task starts with its failing tests.

## 1. Waiting repositories

- [x] 1.1 Keep `pull` in the hub's instances; verify the scenario "Waiting instance" of the hub
- [x] 1.2 Report a repository with the mark as `waiting`, do not ask about it, and drop the mark when its file is there; verify the scenarios of "Waiting for a pull request"

## 2. Pull requests

- [x] 2.1 Get the content of a new instance file apart from writing it, and find the components at a commit without one; verify that the existing tests of `instance` and `scan` pass, and the scenario "Feature branch checked out"
- [x] 2.2 Open the pull request and record it; verify the scenarios of "Registering with a pull request", "Registering from GitHub" and "What the registration's pull request says"
- [x] 2.3 Look at GitHub for each repository that is new or waiting; verify the scenarios of "Checking what is on GitHub"
- [x] 2.4 Add the `frip/discover-` prefix to those `pulls.Find` looks for; verify the scenarios "Registration still open" in `adopt`, `update` and `setup`

## 3. The command

- [x] 3.1 Add `--pr`; verify the scenarios of "Discover without a terminal", "What registration pull requests need" and "Failures while registering with pull requests"

## 4. Docs

- [x] 4.1 Update the user guide (`frip discover`, onboarding, the hub, "frip changes nothing on GitHub unless you ask"), the glossary, and the Architecture section of `AGENTS.md`
- [x] 4.2 Run `make qa`

Then archive the change in the same PR and mark it ready.
