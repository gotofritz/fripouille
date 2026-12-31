# update Delta

## ADDED Requirements

### Requirement: Update of a computed block
`frip update` SHALL write the block of `tooling/dependabot` again when it is not what frip works out for the repository, after the other units of that update. It SHALL change nothing outside the block, and show the difference before it writes. It SHALL NOT merge edits made inside the block.

#### Scenario: New component
- **WHEN** a repository with the block gets a component `ui` with a `package.json`, and the user runs `frip update`
- **THEN** the block on the new branch has an entry for `npm` in `/ui`, and the rest of the file is as it was

#### Scenario: Edited block
- **WHEN** the user changed `weekly` to `daily` inside the block, and runs `frip update`
- **THEN** the difference shows `daily` going back to `weekly` before frip asks

#### Scenario: Up to date
- **WHEN** the block is what frip works out
- **THEN** `frip update` does not list it
