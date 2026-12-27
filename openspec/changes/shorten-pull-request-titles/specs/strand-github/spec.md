# Spec Delta

## ADDED Requirements

### Requirement: What the title check refuses
The workflow of `github/pr-title` SHALL fail when the pull request's title is not a Conventional Commit, or has more than 72 characters. It SHALL NOT limit the length when Dependabot opened the pull request. It SHALL check again when the title is edited.

#### Scenario: Longest title allowed
- **WHEN** a title is a Conventional Commit of 72 characters
- **THEN** the check passes

#### Scenario: Title too long
- **WHEN** a title is a Conventional Commit of 73 characters
- **THEN** the check fails, and says the limit and the title's length

#### Scenario: Title of Dependabot
- **WHEN** Dependabot opened the pull request, and its title is a Conventional Commit of 90 characters
- **THEN** the check passes

#### Scenario: Not a Conventional Commit
- **WHEN** Dependabot opened the pull request, and its title is `Bump cobra`
- **THEN** the check fails
