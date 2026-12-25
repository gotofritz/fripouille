# Tasks

Every Go task is test first (`red -> green -> refactor`, see the `tdd` skill).

## 1. Talking to both sides

- [ ] 1.1 Add `internal/hcp`: find the login, list organizations, read, create and update a workspace, create and delete a token; verify with `httptest`, including a refused login, no login, and that errors never hold a token
- [ ] 1.2 Read from `ghx` what setup needs: visibility, admin access, the values of the two variables, and rulesets with the branches they cover; verify against the fake `gh`
- [ ] 1.3 Add `ghx.Writer`: set a variable and set a secret from standard input, and let `gh` ask for one on the terminal; verify that no value is among the arguments

## 2. The command

- [ ] 2.1 Add `internal/setup`: from what exists, the list of steps; verify the Setup command, Workspace and Renewing tokens scenarios
- [ ] 2.2 Run the steps in order, stop at a failure and delete a token that was not saved; verify the Interrupted setup scenarios
- [ ] 2.3 Print the import blocks; verify the Import blocks scenarios with golden output, and that Terraform's formatter leaves it unchanged
- [ ] 2.4 Add `frip setup <strand>` with `--org`, `--workspace` and `--renew`; verify the refusals, the question and the Tokens stay private scenarios with CLI tests

## 3. Whole change

- [ ] 3.1 Update `docs/user-guide.md` (main idea, commands, GitHub settings: replace the `[TBD]`), `docs/glossary.md` and `AGENTS.md` Architecture; verify with a search that nothing still says only `status` uses the network
- [ ] 3.2 Run `make qa`, then the built binary with a fake `gh` and a fake HCP Terraform: from nothing, again, and after a failure half way

## Workflow follow-up

- Archive the change (`/openspec-archive-change`) in the same PR, then mark the PR ready for review.
- Ask the user to run it on miyagi before merging: a cloud session has no HCP Terraform login and may not write Actions secrets.
