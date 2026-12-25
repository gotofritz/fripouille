# Tasks

Every Go task is test first (`red -> green -> refactor`, see the `tdd` skill).

## 1. Files, for both strands

- [ ] 1.1 Find a component's missing units in one place, for `status` and `setup`; verify that status reports as before
- [ ] 1.2 Let a strand write its starters from plain data: the Makefile, `main.tf` and `imports.tf`; verify the Makefile starter, Settings starter and Import blocks scenarios with golden files, the arguments of `main.tf` against `infra/modules/repository/variables.tf`, and that Terraform's formatter leaves both files unchanged
- [ ] 1.3 Add `internal/setup`: plan the files and commit them on the branch through `gitx.Writer`; verify the Files land on a new branch scenarios
- [ ] 1.4 Add `frip setup make` with `--component` and `--yes`; verify the Setup command and Setup confirmation scenarios, and that it runs neither `gh` nor a request

## 2. Outside the files, for github

- [ ] 2.1 Add `internal/hcp`: find the login, list organizations, read, create and update a workspace, create and delete a token; verify with `httptest`, including a refused login, no login, and that errors never hold a token
- [ ] 2.2 Read from `ghx` what setup needs: the repository's settings, visibility and admin access, the values of the two variables, and rulesets with their branches and checks; verify against the fake `gh`
- [ ] 2.3 Add `ghx.Writer`: set a variable and set a secret from standard input, and let `gh` ask for one on the terminal; verify that no value is among the arguments
- [ ] 2.4 Plan the outside steps; verify the Needs outside the repository, Workspace and Renewing tokens scenarios
- [ ] 2.5 Run the steps in order, stop at a failure and delete a token that was not saved; verify the Interrupted setup scenarios
- [ ] 2.6 Add `frip setup github` with `--org`, `--workspace` and `--renew`; verify the Setup refusals, New tokens and Tokens stay private scenarios with CLI tests

## 3. Whole change

- [ ] 3.1 Update `docs/user-guide.md` (main idea, Bring a repository onto the shared includes, Seed a new repository, commands, GitHub settings), `docs/glossary.md` and `AGENTS.md` Architecture; verify with a search that nothing still says only `status` uses the network or only `update` writes in repositories
- [ ] 3.2 Run `make qa`, then the built binary: `frip setup make` on a new Go repository followed by `make help`, and `frip setup github` with a fake `gh` and a fake HCP Terraform, from nothing, again, and after a failure half way

## Workflow follow-up

- Archive the change (`/openspec-archive-change`) in the same PR, then mark the PR ready for review.
- Ask the user to run it on miyagi before merging: a cloud session has no HCP Terraform login and may not write Actions secrets.
