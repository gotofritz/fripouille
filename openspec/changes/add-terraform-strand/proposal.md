# Proposal

## Why

Seven repositories keep their GitHub settings as Terraform, and no two setups
are the same. Three share a module, three use an older single file, and the
blog has its own. Only fripouille's has ever been applied from CI. A fix made
in one, such as a failed plan showing as a green check, stays there.

## What Changes

- A second strand, **terraform**: `frip status --terraform` lists each
  repository's Terraform files and compares them.
- It has one unit, `terraform/github-settings`: the module with the house
  rules, the provider and state settings, the provider lock file, the README
  and the workflow that plans and applies. It always lives in `infra/`, apart
  from the workflow.
- `frip adopt terraform github-settings` and `frip update` work on it as they
  do on shared make includes.
- A repository keeps two files of its own, `infra/main.tf` (its name,
  description, required checks, and anything only it has) and
  `infra/imports.tf`. frip never writes them.
- `frip status` lists the unit as missing from a repository that has
  Terraform files in any other shape or folder.
- **BREAKING** The verbose status report calls units `units` and
  `missing_units` instead of `includes` and `missing_includes`, since a unit
  is no longer always a make include. The summary's issues say `unit` too.
- fripouille's own `infra/` becomes the first version, with these changes:
  - squash commits always take the pull request's title
  - secret scanning and push protection are on
  - visibility is not a setting, and planning for a private repository fails
    with a message saying why
  - GitHub Pages is explicitly left alone
  - being a template repository is off unless `main.tf` says otherwise

### Decisions

1. **Public repositories only.** GitHub's free plan refuses rulesets on
   private ones. The module never changes visibility: a fixed `public` would
   publish a private repository, and an option could take the blog offline.
2. **The folder is fixed.** The unit is looked for in `infra/` and nowhere
   else, so `terraform/github/` shows as missing the unit.
3. **A repository without Terraform is not told it lacks the unit.** Eight have
   none today, and two of those are private.

### Not in this change

- HCP Terraform workspaces, GitHub variables and secrets:
  `frip setup terraform`, issue #42.
- Moving the other repositories onto the unit: issue #43. The blog goes last,
  because it publishes to GitHub Pages.
- Adding a unit to a repository that lacks it: issue #16.
- A shared `make infra` target: issue #24.

## Capabilities

### New Capabilities

- `strand-terraform`: which files are Terraform, what the
  `terraform/github-settings` unit is made of, and when it is missing.

### Modified Capabilities

- `versions`: a unit can belong to the whole repository, not only to a
  component's `mk/` folder.
- `adopt`: adopts a unit that belongs to the whole repository.
- `update`: merges such a unit at its own paths.
- `status`: reports `units` and `missing_units`.

## Impact

- `internal/strand`: the new strand, and units that say which folder their
  paths start from.
- `internal/status`, `internal/adopt`, `internal/update`: no longer assume that
  a unit sits in one component's `mk/` folder.
- `infra/` and `.github/workflows/terraform.yml`: merging this applies the new
  settings to fripouille on GitHub.
- `README.md`, `AGENTS.md`, `docs/user-guide.md`, `docs/glossary.md`.
- No new dependencies. frip still never runs `terraform` or uses the network.
