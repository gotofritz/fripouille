# Spec Delta

## ADDED Requirements

### Requirement: Unit versions in status
For each strand file of an instance, `frip status` SHALL report its unit key and a `version` state: `current` (same fingerprint as the latest version and synced to it), `behind` (synced to an older version, unchanged since), `modified` (fingerprint differs from its synced version), `unsynced` (the unit has versions but the instance has no `synced` entry), or `untracked` (the unit has no versions). States other than `untracked` SHALL include the synced and latest version numbers that apply.

#### Scenario: Behind
- **WHEN** an instance is synced to version 3 of `make/cli/mk/go.mk`, its file still matches version 3, and the latest version is 4
- **THEN** status reports `mk/go.mk` as `behind` with synced 3 and latest 4

#### Scenario: Modified locally
- **WHEN** an instance is synced to version 4 and its `mk/go.mk` has since changed
- **THEN** status reports it as `modified` with synced 4

#### Scenario: Not a unit yet
- **WHEN** the hub has no versions of `make/spa/Makefile`
- **THEN** status reports that file as `untracked`
