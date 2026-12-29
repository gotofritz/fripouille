# Spec Delta

## ADDED Requirements

### Requirement: Edits to shared files are refused
The hook of `agents/common` SHALL refuse an edit that Claude Code's `Write` or `Edit` tool makes to a file of a unit listed under `synced` in the repository's `.fripouille.yml`, including a file the unit does not have yet. The refusal SHALL name the file and the unit, and say where a repository's own changes go and how a shared file is changed.

#### Scenario: Shared include
- **WHEN** `music-tools` has `make/python` under `synced`, the branch is `72-feature-retire-cli`, and an agent edits `mk/python.mk`
- **THEN** the edit is refused, and the reason names `make/python` and the `Makefile`

#### Scenario: File that is not listed itself
- **WHEN** `github/settings` is under `synced` with the path `infra/modules/repository/main.tf`, and an agent edits `infra/versions.tf` on the branch `fix-typo`
- **THEN** the edit is refused

#### Scenario: Component in a folder
- **WHEN** `nutrisho` has `make/python` under `synced` for the component `server`, and an agent edits `server/mk/python.mk` on the branch `fix-typo`
- **THEN** the edit is refused

#### Scenario: Every unit
- **WHEN** a repository has every unit frip knows under `synced`, and an agent edits a file of any of them on the branch `fix-typo`
- **THEN** the edit is refused

### Requirement: Files of the repository can be edited
The hook SHALL let through an edit to a file that is in no unit under `synced`, and every edit in a repository without a `.fripouille.yml`.

#### Scenario: Own files beside shared ones
- **WHEN** an agent edits `Makefile`, `mk/release.mk`, `infra/main.tf`, `AGENTS.md`, `.claude/settings.json` or a skill of the repository's own
- **THEN** the edit goes through

#### Scenario: Unit the repository does not have
- **WHEN** `make/go` is not under `synced`, and an agent writes `mk/go.mk`
- **THEN** the edit goes through

#### Scenario: Not managed
- **WHEN** a repository has no `.fripouille.yml`, and an agent edits `mk/common.mk`
- **THEN** the edit goes through

### Requirement: Branches for shared files
The hook SHALL let through an edit to a shared file when the current branch is made for it: its name is `[<issue>-]<type>-frip-<slug>`, or starts with `frip/`.

#### Scenario: Improvement for every repository
- **WHEN** the branch is `chore-frip-make-python` or `24-feature-frip-terraform`, and an agent edits `mk/python.mk`
- **THEN** the edit goes through

#### Scenario: Conflict in an update
- **WHEN** the branch is `frip/update-2026-12-28-1`, and an agent edits `mk/python.mk`
- **THEN** the edit goes through

#### Scenario: No branch
- **WHEN** HEAD is detached, and an agent edits `mk/python.mk`, which is shared
- **THEN** the edit is refused
