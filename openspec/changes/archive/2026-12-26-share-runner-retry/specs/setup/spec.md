# Spec Delta

## ADDED Requirements

### Requirement: Setting up the retry
`frip setup github` SHALL add `github/retry` to an instance with a macOS job, and SHALL leave it out, without a note, of one with none. With `--pr` it SHALL look at the workflows of GitHub's default branch. When the unit is the one asked for and there is no macOS job, frip SHALL say that there is nothing to add. It SHALL never record the unit as not needed for that reason.

#### Scenario: Retry without a macOS job
- **WHEN** `yarkie` has no macOS job and lacks `retry`, and the user runs `frip setup github --pr` in the root
- **THEN** `yarkie` gets no `retry`, and nothing is said about it

#### Scenario: Copy that is not recorded
- **WHEN** `luthor` has its own `retry.yml`, not recorded, and the user runs `frip setup github retry --pr` in it
- **THEN** the pull request replaces it, adds the script, and stays open

#### Scenario: Asked for by name
- **WHEN** the user runs `frip setup github retry` in a repository with no macOS job
- **THEN** frip says there is nothing to add and changes nothing, as for a unit of another language
