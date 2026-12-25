# Proposal

## Why

Files are half of `github/settings`. Before its workflow can apply anything, a
repository also needs a workspace in HCP Terraform, two Actions variables and two
Actions secrets (#42). By hand that is about a dozen steps on two websites, and
seven repositories still need them (#43). `frip status` now says when they are
missing, but not how to fix it.

## What Changes

- **New command `frip setup github`**, run inside a repository. It looks at what
  is there, shows what it would add, asks once, and then:
  - creates the HCP Terraform workspace, in Local mode
  - sets `TF_CLOUD_ORGANIZATION` and `TF_WORKSPACE`
  - creates an HCP Terraform token for this repository, and saves it as
    `TF_API_TOKEN`
  - opens GitHub's form for a fine-grained token with its fields filled in, and
    lets `gh` ask for the token and save it as `TF_GITHUB_TOKEN`
- What already exists is left alone, so running it again finishes what is missing.
  `--renew` replaces the two tokens, for when one has expired.
- It prints the `import` blocks for what the repository already has on GitHub, so
  that Terraform takes it over instead of making a second one.
- It changes no file in the repository, never runs `terraform`, and applies
  nothing. The pull request with the files still does that.

  ```text
  $ frip setup github
  gotofritz/miyagi: this will
    create the HCP Terraform workspace miyagi-workspace in gotofritz
    set the variables TF_CLOUD_ORGANIZATION and TF_WORKSPACE
    create an HCP Terraform token and save it as the secret TF_API_TOKEN
    ask you for a GitHub token and save it as the secret TF_GITHUB_TOKEN
  Go ahead? [y/N]
  ```

## Capabilities

### New Capabilities

- `setup`: `frip setup github`, what it creates, what it refuses, and how it
  treats tokens

### Modified Capabilities

- `strand-github`: `frip setup github` may contact HCP Terraform; every other
  command still may not

## Impact

- **frip's first command that changes something outside your machine, and the
  first that handles a token.** Both are limited to this command.
- A new package for the HCP Terraform API, a writer beside the read-only `gh`
  runner, and one that puts the steps together. No new Go dependency.
- Needs `gh`, signed in, and one `terraform login` on the machine.
- `docs/user-guide.md`, `docs/glossary.md` and `AGENTS.md`.
