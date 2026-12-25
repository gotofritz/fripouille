# Proposal

## Why

Seven repositories keep their GitHub settings as Terraform, and no two setups
are the same. Three share a module, three use an older single file, and the
blog has its own. Only fripouille's has ever been applied from CI. A fix made
in one, such as a failed plan showing as a green check, stays there.

Workflows drift the same way: five repositories check pull request titles, with
five versions of the workflow. The two belong together, since a workflow applies
the settings and the settings name the checks that workflows report.

## What Changes

- A second strand, **github**: `frip status --github` lists and
  compares each repository's Terraform files and its files in `.github/`:
  workflows, Dependabot, templates, code owners.
- It has one unit for now, `github/settings`: the module with the house
  rules, the provider and state settings, the provider lock file, the README
  and the workflow that plans and applies. It always lives in `infra/`, apart
  from the workflow.
- `frip adopt github settings` and `frip update` work on it as they
  do on shared make includes.
- A repository keeps two files of its own, `infra/main.tf` (its name,
  description, required checks, and anything only it has) and
  `infra/imports.tf`. frip never writes them.
- `frip status` lists the unit as missing from every repository that lacks it,
  unless the repository says it does not need it. That goes in
  `.fripouille.yml`, by hand, and works for every unit, make includes too:

  ```yaml
  not_needed:
    .: [github/settings]
  ```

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

1. **One strand, named after the platform.** Every resource in the Terraform
   files is a GitHub one, and the workflows are GitHub Actions. What would work
   elsewhere is in the Makefiles, which the make strand covers. If Terraform is
   later used for something else, that gets a strand of its own.
2. **Public repositories only.** GitHub's free plan refuses rulesets on
   private ones. The module never changes visibility: a fixed `public` would
   publish a private repository, and an option could take the blog offline.
3. **The folder is fixed.** The unit is looked for in `infra/` and nowhere
   else, so `terraform/github/` shows as missing the unit.
4. **Missing until declared otherwise.** frip cannot tell "not yet" from "not
   wanted", so it does not guess. Of the eight repositories without Terraform,
   events-calendar and podcast-creator are private and get an entry in
   `not_needed`; the other six show as missing the unit until each is decided.

### Not in this change

- HCP Terraform workspaces, GitHub variables and secrets:
  `frip setup github`, issue #42.
- Shared workflows other than the one that applies the settings: issue #44.
- Moving the other repositories onto the unit: issue #43. The blog goes last,
  because it publishes to GitHub Pages.
- Adding a unit to a repository that lacks it: issue #16.
- A shared `make infra` target: issue #24.

## Capabilities

### New Capabilities

- `strand-github`: which files configure GitHub, what the
  `github/settings` unit is made of, and when it is missing.

### Modified Capabilities

- `versions`: a unit can belong to the whole repository, not only to a
  component's `mk/` folder, and a repository can declare the units it does not
  need.
- `adopt`: adopts a unit that belongs to the whole repository.
- `update`: merges such a unit at its own paths.
- `status`: reports `units`, `missing_units` and `not_needed`.

## Impact

- `internal/strand`: the new strand, and units that say which folder their
  paths start from.
- `internal/status`, `internal/adopt`, `internal/update`: no longer assume that
  a unit sits in one component's `mk/` folder.
- `infra/` and `.github/workflows/terraform.yml`: merging this applies the new
  settings to fripouille on GitHub.
- `README.md`, `AGENTS.md`, `docs/user-guide.md`, `docs/glossary.md`.
- No new dependencies. frip still never runs `terraform` or uses the network.
