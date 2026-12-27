# Spec Delta

## ADDED Requirements

### Requirement: Length of an update's subject
The subject of a commit that `frip update` makes, with or without `--pr`, SHALL have at most 72 characters. It SHALL name the updated units with their new versions, and the component when that is not the top folder. When that is longer than 72 characters, it SHALL give the number of updated units instead.

#### Scenario: One unit updated
- **WHEN** `a` is updated from version 3 to 4 of `make/go`
- **THEN** the subject is `chore: frip update make/go to v4`

#### Scenario: Too many updates to name
- **WHEN** nine units of `a` are updated with `--pr`, and a tenth has a conflict
- **THEN** the pull request's title is `chore: frip update 9 units`, and its description lists the nine with their old and new versions, and the one left out
