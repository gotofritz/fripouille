# Tasks

Each task starts with its failing tests.

## 1. git and gh

- [x] 1.1 Let `gitx.Runner`'s committed-file reads take a revision; verify that the existing update, adopt and setup tests pass
- [x] 1.2 Add `gitx.Writer` methods to fetch one branch of `origin` and to push a commit to a new branch, refusing one that exists; verify against a local bare repository that branches, index and files stay as they were
- [x] 1.3 Add to `ghx` a read of the open pull requests from `frip/update-` branches, the checks a branch requires, and a workflow's plan for a commit, and `Writer` methods that open a pull request and set it to merge; verify with the fake `gh`

## 2. update

- [x] 2.1 Plan from a given commit; verify the scenarios "Local main is behind", "Work in progress on another branch" and "Already updated on GitHub"
- [x] 2.2 Push and open the pull request, with its title and description; verify the scenarios of "Opening the pull requests" and "What the pull request says"
- [x] 2.3 Skip an instance with an open update pull request, and carry on past a failure; verify the scenarios of "One open update at a time" and "Failures while opening pull requests"

- [x] 2.4 Set pull requests to merge; verify the scenarios of "Merging when the checks pass"
- [x] 2.5 Wait for the settings plans, with an injected clock, and decide on each; verify the scenarios of "Merging a settings update"

## 3. The command

- [x] 3.1 Add `--pr` to `frip update`, with one question after all the plans; verify the scenarios of "One question for all pull requests", "What pull requests need" and "Piped output" with `--pr`

## 4. Docs

- [x] 4.1 Update the user guide (what frip pushes and merges, the update steps, `frip update`), `README.md` and the Architecture section of `AGENTS.md`; verify that no text still says frip never pushes
- [x] 4.2 Run `make qa`

Then archive the change in the same PR and mark it ready.
