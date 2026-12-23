# Proposal

## Why

The user wants workflows, Dependabot config, pull request and issue
templates, and CODEOWNERS kept consistent across repositories. Workflow
copies already drift: griot's Terraform workflow can show a failed plan
as green, and this repository's copy fixes that. The survey needs a
github strand to show these files side by side.

## What Changes

- New github strand, selected with `frip survey --github`.
- It includes, from the project's own `.github/` folder: workflows, local
  actions, Dependabot config, pull request templates, issue templates and
  `CODEOWNERS`.
- Other files under `.github/` (`FUNDING.yml`, READMEs) are not included.
  Copilot instruction files under `.github/` belong to the agents strand.

## Capabilities

### New Capabilities

- `strand-github`: which files belong to the github strand and its flag.

### Modified Capabilities

None.

## Impact

- New package `internal/strand/github`, registered in `strand.All()`.
- No new dependencies.
- Depends on `add-make-strand` (strand framework). Independent of the
  terraform and agents strands.
