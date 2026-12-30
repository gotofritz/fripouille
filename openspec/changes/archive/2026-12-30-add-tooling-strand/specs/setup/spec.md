# Spec Delta

## ADDED Requirements

### Requirement: Setting up tooling in one component
`frip setup tooling`, run inside an instance, SHALL work on the component holding the current folder, or `--component`, as for make.

#### Scenario: Tooling of one component
- **WHEN** `nutrisho` has the components `server`, in Python, and `extension`, in TypeScript, and the user runs `frip setup tooling` in `server`
- **THEN** `server/ruff.shared.toml` is added, and nothing outside `server` but `.fripouille.yml` changes

## MODIFIED Requirements

### Requirement: Files that are not recorded
When the instance has a github or tooling unit with no `synced` entry, `frip setup` SHALL put the store's latest version in place of its files and record it, naming the files that change in the question. It SHALL leave alone a unit declared as not needed, and one that is recorded, whatever its version. It SHALL NOT add starters for a unit that was there.

#### Scenario: Own title check
- **WHEN** `griot` has its own `.github/workflows/pr-title.yml`, not recorded, and the user runs `frip setup github pr-title --pr`
- **THEN** the pull request replaces the file with the latest version and records it, and stays open for the user

#### Scenario: Same content
- **WHEN** the file that is there is the same as the latest version
- **THEN** only `.fripouille.yml` changes

#### Scenario: Keeping its own
- **WHEN** the instance declares `github/pr-title` under `not_needed` and has the file
- **THEN** `frip setup github` leaves the file alone

#### Scenario: Own linter settings
- **WHEN** `podcast-creator` has its own `.golangci.yml`, not recorded, and the user runs `frip setup tooling --pr`
- **THEN** the pull request replaces the file with the latest version and records it, and stays open for the user
