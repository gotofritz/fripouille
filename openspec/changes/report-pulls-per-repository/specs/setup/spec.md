# Spec Delta

## ADDED Requirements

### Requirement: Reporting each setup's pull request
With `--pr`, `frip setup` SHALL print, for each repository in turn, the address of the pull request it opened and, on the next line, that it merges when its checks pass, or that it is left open and why.

#### Scenario: Several repositories
- **WHEN** `a`'s `main` requires a check, `b`'s requires none, and both get a pull request
- **THEN** the line under `a`'s address says that it merges when its checks pass, and the line under `b`'s, before anything about another repository, that it is for the user to merge
