# Spec Delta

## RENAMED Requirements

- FROM: `### Requirement: Edits to shared files are refused`
- TO: `### Requirement: Reminder at edits to shared files`
- FROM: `### Requirement: Files of the repository can be edited`
- TO: `### Requirement: No reminder for the repository's own files`

## MODIFIED Requirements

### Requirement: Reminder at edits to shared files
When Claude Code's `Write` or `Edit` tool edits a file of a unit listed under `synced` in the repository's `.fripouille.yml`, including a file the unit does not have yet, the hook of `agents/common` SHALL let the edit through on any branch and remind the agent. The reminder SHALL name the file and the unit, and say where a repository's own changes go and when a shared file may be changed.

#### Scenario: Shared include
- **WHEN** `music-tools` has `make/python` under `synced`, the branch is `72-feature-retire-cli`, and an agent edits `mk/python.mk`
- **THEN** the edit goes through, and the reminder names `make/python` and the `Makefile`

#### Scenario: File that is not listed itself
- **WHEN** `github/settings` is under `synced` with the path `infra/modules/repository/main.tf`, and an agent edits `infra/versions.tf`
- **THEN** the edit goes through with a reminder

#### Scenario: Component in a folder
- **WHEN** `nutrisho` has `make/python` under `synced` for the component `server`, and an agent edits `server/mk/python.mk`
- **THEN** the edit goes through with a reminder

#### Scenario: Every unit
- **WHEN** a repository has every unit frip knows under `synced`, and an agent edits a file of any of them
- **THEN** the edit goes through with a reminder

#### Scenario: No branch
- **WHEN** HEAD is detached, and an agent edits `mk/python.mk`, which is shared
- **THEN** the edit goes through with a reminder

### Requirement: No reminder for the repository's own files
The hook SHALL say nothing about an edit to a file that is in no unit under `synced`, nor about any edit in a repository without a `.fripouille.yml`.

#### Scenario: Own files beside shared ones
- **WHEN** an agent edits `Makefile`, `mk/release.mk`, `infra/main.tf`, `AGENTS.md`, `.claude/settings.json` or a skill of the repository's own
- **THEN** the edit goes through without a reminder

#### Scenario: Unit the repository does not have
- **WHEN** `make/go` is not under `synced`, and an agent writes `mk/go.mk`
- **THEN** the edit goes through without a reminder

#### Scenario: Not managed
- **WHEN** a repository has no `.fripouille.yml`, and an agent edits `mk/common.mk`
- **THEN** the edit goes through without a reminder

## REMOVED Requirements

### Requirement: Branches for shared files
**Reason**: The hook no longer refuses an edit, so no branch needs to let one through.
**Migration**: None. Branches with `frip-` in their name keep working.
