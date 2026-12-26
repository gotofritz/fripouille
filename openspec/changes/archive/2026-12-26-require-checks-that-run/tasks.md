# Tasks

Each task starts with its failing tests.

## 1. The title check

- [x] 1.1 Require `Conventional Commit title` in the module when `pr-title.yml` has that job, and run `terraform.yml` when that file changes; verify each scenario of "Title check required by the settings" with a Terraform test on a mock provider, and that this pull request's plan shows only that check
- [x] 1.2 Update `infra/README.md` and the comment in fripouille's `infra/main.tf`

## 2. Reading workflows

- [x] 2.1 Read a workflow's triggers and jobs, and match a required check to a job; verify "Workflows that run on every pull request" and the names of matrix, unnamed and called jobs in a table of cases
- [x] 2.2 Read `not_required` from `.fripouille.yml`, kept when frip writes the file; verify that an unknown key still gives a warning

## 3. Status

- [x] 3.1 Ask for the default branch and its required checks, and report the workflows in the summary and the verbose report; verify the scenarios of "Workflows main does not wait for" and "Workflows not required on purpose"

## 4. Setup

- [x] 4.1 Fill in `required_checks` from the workflows; verify the scenarios of "Required checks of a new settings file"

## 5. Documents

- [x] 5.1 Update the user guide (`frip status`, the instance file, GitHub settings), the glossary and `AGENTS.md`
- [x] 5.2 Run `frip status` on clones of all fifteen repositories; verify that only the blog and nutrisho have a workflow named, besides the title checks
- [x] 5.3 Run `make qa`

## Workflow follow-up

- Archived the change in the same PR and mark it ready.
