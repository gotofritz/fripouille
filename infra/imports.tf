# What the repository already has, adopted into the state on the first
# `terraform apply`, so that plan shows changes rather than creations. Once
# applied, these blocks do nothing and can stay or go.
#
# The `main` and `blocked branches` rulesets have no import: the repository
# had no ruleset when this was written, so both are created.

import {
  to = module.fripouille.github_repository.this
  id = "fripouille"
}

import {
  to = module.fripouille.github_branch_default.this
  id = "fripouille"
}
