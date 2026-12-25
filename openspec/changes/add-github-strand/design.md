# Design

## Context

Units exist for the make strand only, and three packages rely on its shape:

- `status` and `adopt` offer a strand the files of one component. A file
  belongs to the nearest component above it, so `infra/versions.tf` belongs to
  `infra` and the workflow to `.`.
- `update` and `adopt` build a unit's paths from the folder of its main file.
- `adopt` checks for uncommitted helper files in the folder named after the
  main file.

The settings unit spans `infra/` and `.github/`, so none of the three fits.

## Goals / Non-Goals

**Goals:**

- The module and the workflow that applies it change together, in one version.
- A third strand with units of either kind needs no change outside
  `internal/strand`.

**Non-Goals:**

- Parsing HCL. Files are compared as text.
- Checking that `infra/main.tf` calls the module, or that the plan works: the
  workflow's plan does that on the pull request.

## Decisions

### One unit for the whole repository

```text
infra/
  main.tf                  the repository's own: name, checks, extras
  imports.tf               the repository's own
  versions.tf              unit
  .terraform.lock.hcl      unit
  .gitignore               unit
  README.md                unit
  modules/repository/      unit
.github/workflows/
  terraform.yml            unit
```

*Alternative:* two units, one per folder. Rejected: the workflow and the module
rely on each other's paths, and two versions could be updated apart.

*Alternative:* a terraform strand and a separate workflows strand. Rejected: this
workflow would belong to both, and the required checks in `main.tf` are job
names from the other workflows.

### How a strand says so

`strand.Unit` gets a base folder, which `Rel` strips and `update` puts back:
`mk` for make, empty for github. A strand whose units belong to the whole
repository says so with a small optional interface, like `Itemizer`. Callers
then give it every file of the instance and use component `.`. They read a
unit's own list of paths instead of deriving them from the main file.

For the uncommitted check, a unit names the folders and files to look at, so a
new, uncommitted file in `infra/modules/repository/` still stops an adoption.

### The lock file is in the unit

A provider constraint in `versions.tf` that the lock file does not satisfy
makes `terraform init` fail, so they travel together. It must hold checksums
for macOS and Linux (`terraform providers lock`), as fripouille's plan runs on
one and the user works on the other.

*Trade-off:* a Dependabot bump in one repository shows there as `modified`.
Adopting it sends it to the others.

### The report says `units`

`includes: { settings: ... }` would be wrong for GitHub settings, and two
names for one thing would double the code. `overrides` and target kinds are
about make and stay.

### Not needed is its own key

`not_needed` sits next to `synced` in `.fripouille.yml`, keyed by component in
the same way, so the decision is committed with the repository it is about.

*Alternative:* a fourth `mode` under `synced`. Rejected: an entry there records
a version the repository received, and here there is none. `mode: local` is
also different: the unit is there, and frip leaves it alone.

There is no command for it yet: it is one line in a file the user already
edits. When `frip update` learns to add missing units (#16), it has to skip the
ones listed here.

### What the module fixes and what it leaves open

| Setting | In the module | In `infra/main.tf` |
| --- | --- | --- |
| merge methods, squash title, auto-merge, rulesets | fixed | |
| secret scanning, push protection | fixed: on | |
| visibility | never changed; a private repository fails the plan | |
| GitHub Pages | ignored | |
| name, description, required checks, topics, wiki, projects | | set |
| template repository | off by default | can turn it on |
| anything else, such as Actions permissions on the blog | | own resource |

Visibility: the module leaves the attribute out and lists it in
`ignore_changes`. A `github_repository` data source gives the current value to a
precondition, whose message says that rulesets need a public repository or a
paid plan. The repository always exists already, since this code lives in it.

Pages is in `ignore_changes` as well. The provider already leaves it alone when
it is not set; the line states it, and survives someone adding a `pages` block.

The module's address stays each repository's choice (`module.fripouille`):
state is keyed by it, and renaming it would need `moved` blocks for nothing.

### Nothing personal in frip

frip's code holds only the unit's paths. The content, with the GitHub owner in
`versions.tf`, lives in fripouille's `infra/` and in the store.

The README becomes a unit file, so it stops naming fripouille and says "this
repository".

## Risks / Trade-offs

- [Merging changes fripouille's live settings] → the pull request's plan shows
  them. Expected: squash title, secret scanning and push protection, and
  nothing destroyed.
- [An update changes settings in every repository] → `frip update` only makes a
  local branch. Each repository's pull request has its own plan, and nothing
  is applied before its merge.
- [The blog goes offline] → visibility and Pages cannot change through the
  module, and it is moved last, in its own pull request (#43).
- [Scripts that read `includes` from the verbose report break] → one user, and
  the user guide's examples are updated in the same change.

## Migration Plan

1. Merge, which applies the new settings to fripouille.
2. In fripouille, run `frip adopt github settings` and commit
   `.fripouille.yml`.
3. Move the other repositories one by one (#43): copy the unit, write
   `main.tf` and `imports.tf`, then run `frip adopt github settings`,
   which records the version without making a new one.

To undo the settings, revert the pull request: the revert is planned and
applied the same way.
