# Spec Delta

## ADDED Requirements

### Requirement: Reporting each pull request
With `--pr`, `frip update` SHALL print, for each repository in turn, the address of the pull request it opened and, on the next line, that it merges when its checks pass, or that it is left open and why. For one that has to wait for its Terraform plan, that line SHALL say so, and frip SHALL report the result, naming the repository, after it has opened all of them.

#### Scenario: Several repositories
- **WHEN** `a`'s `main` requires a check, `b`'s requires none, and both get a pull request
- **THEN** the line under `a`'s address says that it merges when its checks pass, and the line under `b`'s, before anything about another repository, that it is for the user to merge

#### Scenario: Waiting for a plan
- **WHEN** the updates of `a` and `b` change `github/settings`
- **THEN** both are opened before frip waits for a plan, and each result names its repository

#### Scenario: One fails
- **WHEN** `a`'s pull request cannot be opened and `b`'s can
- **THEN** `a`'s line gives the reason, and `b`'s address and outcome follow
