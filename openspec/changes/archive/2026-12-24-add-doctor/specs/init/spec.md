# Spec Delta

## MODIFIED Requirements

### Requirement: Store required
Every command except `init`, `doctor`, `version` and `help` SHALL check, before doing anything else, that the store holds a `hub.yml`. When it does not, the command SHALL fail with a non-zero exit status, naming the store folder it looked in and telling the user to run `frip init`. A missing config file SHALL NOT be an error: frip then looks for the store at its default location.

#### Scenario: Not initialised
- **WHEN** no store exists and the user runs `frip discover`
- **THEN** frip exits with a non-zero status, names the store folder, says to run `frip init`, and writes nothing

#### Scenario: No config, default store
- **WHEN** there is no config file and the default store holds a `hub.yml`
- **THEN** `frip discover` runs with default settings

#### Scenario: Doctor before init
- **WHEN** no store exists and the user runs `frip doctor`
- **THEN** doctor runs and reports the missing store instead of the Store required error
