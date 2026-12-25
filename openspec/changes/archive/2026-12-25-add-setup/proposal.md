# Proposal

## Why

`frip status` says what a repository is missing, and nothing adds it. `frip update`
only touches units a repository already has (#16), so the first copy is made by
hand. `github/settings` also needs a workspace in HCP Terraform, two Actions
variables and two Actions secrets (#42): about a dozen steps on two websites, for
seven repositories (#43).

## What Changes

- **New command `frip setup <strand>`**, run inside a repository: it gives the
  repository that strand. Each command then has one job: `status` finds what is
  missing, `setup` adds it, `update` keeps it current, `adopt` publishes an
  improvement.

  | | `frip setup make` | `frip setup github` |
  | --- | --- | --- |
  | shared files | the missing includes, `mk/common.mk`, `mk/go.mk`... | `infra/`'s shared part and the workflow |
  | starters, when there are none | a `Makefile` with the `include` lines | `infra/main.tf` and `infra/imports.tf`, from the settings on GitHub now |
  | outside the files | nothing | HCP workspace, two variables, two secrets |

- The files go on a new branch, `frip/setup-<strand>`, with their versions
  recorded, as `frip update` does. What is checked out stays as it is, and no
  `frip adopt` is needed.
- It shows everything first and asks once. What exists is left alone, so running it
  again finishes what is missing.

  ```text
  $ frip setup github
  gotofritz/miyagi: this will
    create the HCP Terraform workspace miyagi-workspace in gotofritz
    set the variables TF_CLOUD_ORGANIZATION and TF_WORKSPACE
    create an HCP Terraform token and save it as the secret TF_API_TOKEN
    ask you for a GitHub token and save it as the secret TF_GITHUB_TOKEN
    add github/settings version 1 on the new branch frip/setup-github
      replacing infra/versions.tf and .github/workflows/terraform.yml
  Go ahead? [y/N]
  ```

- `frip setup github --renew` replaces the two tokens, for when one has expired.
- It never pushes, never runs `terraform` or `make`, and applies nothing. The merge
  of the pull request does.

## Capabilities

### New Capabilities

- `setup`: `frip setup`: the files it adds, the starters, what it sets up on
  GitHub and HCP Terraform, and how it treats tokens

### Modified Capabilities

- `strand-github`: `frip setup github` may contact HCP Terraform; every other
  command still may not

## Impact

- **frip's first command that changes something outside your machine, and the
  first that handles a token.** Both are limited to `frip setup github`.
  `frip setup make` stays offline.
- A second command that writes in repositories, with the same writer and limits as
  `update`.
- A new package for the HCP Terraform API, a writer beside the read-only `gh`
  runner, and one that puts the steps together. No new Go dependency.
- `frip setup github` needs `gh`, signed in, and one `terraform login`.
- `docs/user-guide.md`, `docs/glossary.md` and `AGENTS.md`.
- Closes #16 and #42. Creating a repository from nothing stays in #17.
