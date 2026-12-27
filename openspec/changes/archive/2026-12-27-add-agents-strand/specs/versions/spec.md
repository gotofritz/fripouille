# Spec Delta

## ADDED Requirements

### Requirement: Links in a unit
A symbolic link among a unit's files SHALL be stored, fingerprinted and written as a link, by its target, and never followed. frip SHALL refuse to adopt a unit with a link whose target is absolute or outside the repository.

#### Scenario: Skill linked for Claude
- **WHEN** `agents/tdd` is adopted from an instance where `.claude/skills/tdd` is a link to `../../.agents/skills/tdd`, and set up in another
- **THEN** the other instance has the same link

#### Scenario: Link to a home folder
- **WHEN** `.claude/skills/tdd` is a link to `/Users/me/skills/tdd` and the user runs `frip adopt agents tdd`
- **THEN** frip refuses, names the link, and nothing changes

## MODIFIED Requirements

### Requirement: Unit identity
A unit SHALL be a piece of a strand that frip versions as a whole, identified by the strand and the unit's name, written `<strand>/<name>`. The make units SHALL be the shared includes, each held by a component, and nothing else of make. The github units SHALL be `settings`, `pr-title`, `audit-python`, `audit-go`, `audit-javascript`, `release-go` and `retry`, and the agents units those `strand-agents` names, all held by component `.`. Neither function nor repository SHALL be part of the key.

#### Scenario: Unit key
- **WHEN** go cli component `api/.` and go library component `lib/.` both have `mk/go.mk`
- **THEN** both hold the same unit, `make/go`

#### Scenario: Same target, other group
- **WHEN** a python component and a swift component both have a `help` target from `mk/common.mk`
- **THEN** both hold the same unit, `make/common`, and `help` has no unit of its own

#### Scenario: Local target
- **WHEN** component `api/.` has `mk/release.mk` and a `seed-db` target in its `Makefile`
- **THEN** neither is a unit

#### Scenario: Other workflow
- **WHEN** an instance has `.github/workflows/ci.yml`
- **THEN** it is not a unit

#### Scenario: Agents unit
- **WHEN** an instance has `.agents/rules/common.md` and a component `server`
- **THEN** `agents/common` is held by component `.`
