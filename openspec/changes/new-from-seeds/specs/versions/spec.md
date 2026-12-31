## ADDED Requirements

### Requirement: Seeds in the instance file
A repository's `.fripouille.yml` SHALL accept a `seeds` list of folders in the repository, each of which is a seed. An entry that is not a folder inside the repository, or is the repository's top folder, SHALL be a warning, and SHALL otherwise be ignored.

#### Scenario: Seeds read back
- **WHEN** `.fripouille.yml` has `seeds: [python-cli, go-cli]`
- **THEN** the repository has those two seeds, and `frip status` gives no warning about the key

#### Scenario: Outside the repository
- **WHEN** `seeds` has `../other`
- **THEN** a warning names it, and the other entries are read
