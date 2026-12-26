# Require the checks that run

## Why

podcast-creator could merge a pull request while its tests were still running: its `main` required no checks, frip had copied that into `infra/main.tf` as an empty list, and `frip status` called the settings fine (#64). The shared title check now runs in every repository but the blog, and only four of them require it, so a pull request with a bad title can still be merged in the others (#58). Shared settings are there to catch both.

## What Changes

- Version 3 of `github/settings`: `main` requires `Conventional Commit title` in every repository that has the shared `pr-title.yml`, without a line in `infra/main.tf`. A repository without it, such as the blog, is not affected. Adding the workflow later runs Terraform, which then requires it.
- `frip status` names the workflows that run on every pull request and that `main` does not wait for, as an issue of the repository. A workflow counts as waited for when at least one of its jobs is required.
- A repository says that `main` does not wait for a workflow on purpose with a new key in `.fripouille.yml`, `not_required`. The blog needs it, for `hugo.yaml`.
- The shared audits are never named: a vulnerability published today would otherwise block every pull request.
- `frip setup github` fills in `required_checks` from the repository's workflows when GitHub requires none, instead of writing an empty list.

Not part of this: adding a repository's own checks to an `infra/main.tf` that is already there. frip says what is missing, and the user edits the file.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `strand-github`: the settings require the title check where its workflow is.
- `status`: workflows that `main` does not wait for, and `not_required`.
- `setup`: the required checks of a new `infra/main.tf`.

## Impact

- `infra/modules/repository/main.tf`, `infra/README.md` and `.github/workflows/terraform.yml`: a new version of `github/settings` to adopt. In most repositories its pull request has a change in the Terraform plan, so the user merges it.
- `internal/strand` (reading a workflow's triggers and jobs), `internal/instance`, `internal/status`, `internal/setup`; the user guide, the glossary and `AGENTS.md`.
- `frip status` makes two more read-only requests to GitHub for each repository with the settings.
- An older `frip` cannot read a `.fripouille.yml` with `not_required`.
