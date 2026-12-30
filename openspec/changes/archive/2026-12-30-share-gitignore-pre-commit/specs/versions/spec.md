# versions Delta

## ADDED Requirements

### Requirement: Versions of a block unit
A version of a block unit SHALL hold the lines between the markers, without the markers and without the rest of the file, under the file's path. Its fingerprint SHALL be over those lines, without the indentation they all share.

#### Scenario: Content of a block
- **WHEN** `fripouille`'s `.gitignore` has a block with `.env` and, below it, `bin/`, and the block is adopted as version 1
- **THEN** the store's `units/tooling/gitignore/1/.gitignore` has `.env` and not `bin/`

#### Scenario: Own lines differ
- **WHEN** two repositories have the same block and different lines below it
- **THEN** their `tooling/gitignore` fingerprints are equal
