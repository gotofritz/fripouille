# Proposal

## Why

Several of the user's repositories manage infrastructure, and GitHub
repository settings, with Terraform. The layout varies: this
repository keeps it in `infra/`, griot in `terraform/github/`. Copies
drift: griot still lacks the provider and workflow fixes this
repository's copy got. The survey needs a terraform strand to show this.

## What Changes

- New terraform strand, selected with `frip survey --terraform`.
- It includes `*.tf`, `*.tf.json`, `*.tfvars` and `.terraform.lock.hcl`
  wherever they are in the project, and skips `.terraform/` caches.
- It also reports which directories hold Terraform files, so `infra`
  versus `terraform/github` layouts are visible.
- It never runs `terraform` and never contacts a backend or registry.

## Capabilities

### New Capabilities

- `strand-terraform`: which files belong to the terraform strand, its
  directories, its flag, and the no-execution guarantee.

### Modified Capabilities

None.

## Impact

- New package `internal/strand/terraform`, registered in `strand.All()`.
- No new dependencies.
- Depends on `add-make-strand` (strand framework). Independent of the
  github and agents strands.
