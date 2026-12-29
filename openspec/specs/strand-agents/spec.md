# strand-agents Specification

## Purpose

The agents strand tells frip which files in an instance configure coding
agents, which of them are shared and versioned as units, which instances should
have each unit, and what a repository must do for the shared files to be used.

## Requirements

### Requirement: Agents strand flag
`frip status --agents` SHALL report the agents strand. Combined with other strand flags, it SHALL report the strands named.

#### Scenario: Agents only
- **WHEN** the user runs `frip status --agents`
- **THEN** the report's `strands` is `[agents]`

### Requirement: Agent files
The agents strand SHALL include every file under `.agents/`, `.claude/` and `.gemini/` in the instance's top folder, `.mcp.json` there, and every `AGENTS.md`, `CLAUDE.md` and `GEMINI.md` in the instance outside the folders `frip status` skips.

#### Scenario: Shared and vendor files
- **WHEN** an instance has `AGENTS.md`, `services/api/AGENTS.md`, `.agents/skills/tdd/SKILL.md` and `.claude/settings.json`
- **THEN** its `agents` strand lists all four files

### Requirement: Personal agent files are never read
The agents strand SHALL NOT list, read or fingerprint a file whose name contains `.local.`.

#### Scenario: Local settings
- **WHEN** an instance has `.claude/settings.json`, `.claude/settings.local.json` and `CLAUDE.local.md`
- **THEN** its `agents` strand lists `.claude/settings.json` only

### Requirement: Agents units
The agents units SHALL be `common`, `go`, `python`, `rust`, `swift`, `typescript`, `cli`, `django`, `tdd`, `openspec`, `troglodyte`, `ponytail` and `deai`, held by component `.` for the whole instance. A unit SHALL be its rule `.agents/rules/<name>.md`, its skills in `.agents/skills/` with their links in `.claude/skills/`, and its hooks in `.claude/hooks/`, where it has them. An instance SHALL have a unit when it has its rule or, for one without a rule, the `SKILL.md` of its name.

#### Scenario: Skill with its rule and hook
- **WHEN** an instance has `.agents/rules/tdd.md`, `.agents/skills/tdd/SKILL.md`, `.agents/skills/tdd/references/more.md`, the link `.claude/skills/tdd` and `.claude/hooks/check-tdd.sh`
- **THEN** all five belong to the unit `agents/tdd`

#### Scenario: Hook without a skill
- **WHEN** an instance has `.agents/rules/common.md` and `.claude/hooks/check-branch-name.sh`
- **THEN** both belong to the unit `agents/common`

#### Scenario: Skill of the repository
- **WHEN** `luthor` has `.claude/skills/next-priority-issue/SKILL.md`
- **THEN** the file belongs to no unit

#### Scenario: Status line
- **WHEN** an instance has `.claude/hooks/troglodyte-statusline.sh`
- **THEN** the file belongs to no unit

### Requirement: Missing agents units
`frip status` SHALL list an agents unit as missing, under component `.`, from every instance that should have it, does not, and does not declare it under `not_needed`, when the hub has a version of it. An instance should have a unit named after a language when one of its components is in that language, `cli` when the function of one is `cli`, `django` when the function of one is `django-app`, and every other unit always.

#### Scenario: Language and function
- **WHEN** the hub has versions of every agents unit, and `timbuktu` has one component, in Go with the function `cli`, and none of the units
- **THEN** `go` and `cli` are among the units it is missing, and `python` is not

#### Scenario: Two languages
- **WHEN** the hub has versions of every agents unit, and `nutrisho` has a component in Python, one in TypeScript, and none of the units
- **THEN** `python` and `typescript` are among the units it is missing, and `rust` is not

#### Scenario: Declared function
- **WHEN** `miyagi`'s component `.` is declared `unknown`, and nothing in its files tells its function
- **THEN** `cli` is not listed as missing

#### Scenario: Not needed
- **WHEN** `gotofritz.github.io` declares `not_needed: { .: [agents/tdd] }`
- **THEN** `tdd` is not listed as missing from it

#### Scenario: Django app
- **WHEN** the hub has versions of every agents unit, `crm-jobs` has a component in Python with the function `django-app`, `yarkie` has one in Python with the function `unknown`, and neither has any of the units
- **THEN** `django` is among the units `crm-jobs` is missing, and not among those `yarkie` is missing

### Requirement: Shared files that are not used
For each agents unit an instance has and should have, `frip status` SHALL report an issue when the instance's top `AGENTS.md` does not import the unit's rule with a line `@.agents/rules/<name>.md`, or when `.claude/settings.json` does not name a hook script that the unit needs to be run. It SHALL name the lines or scripts that are missing, and SHALL NOT change either file.

#### Scenario: Rule not imported
- **WHEN** an instance has `.agents/rules/go.md` and its `AGENTS.md` has no line `@.agents/rules/go.md`
- **THEN** its `issues` name that line

#### Scenario: Rule kept for other repositories
- **WHEN** an instance with no component in Python has `.agents/rules/python.md`, and its `AGENTS.md` does not import it
- **THEN** no issue is reported about it

#### Scenario: Hook not run
- **WHEN** an instance has `agents/tdd` and `.claude/settings.json` does not name `.claude/hooks/check-tdd.sh`
- **THEN** its `issues` name that script

#### Scenario: Helper of a hook
- **WHEN** `.claude/settings.json` names `troglodyte-activate.sh` and `troglodyte-mode-tracker.sh`, and not `troglodyte-config.sh`, which they read
- **THEN** no issue is reported

#### Scenario: No AGENTS.md
- **WHEN** an instance has `.agents/rules/common.md` and no `AGENTS.md`
- **THEN** its `issues` name the line `@.agents/rules/common.md`

### Requirement: Agents starters
When the instance has no `AGENTS.md`, `frip setup agents` SHALL add one with an import for the rule of each unit the instance then has and should have. When it has no `CLAUDE.md`, it SHALL add one that imports `AGENTS.md`. When it has no `.claude/settings.json`, it SHALL add one that runs the units' hooks. It SHALL NOT change a file that is there: it SHALL print the lines that are missing and, with `--pr`, put them in the pull request's text and leave the pull request open.

#### Scenario: First AGENTS.md
- **WHEN** `yarkie` has no `AGENTS.md`, has a Python component, and the user runs `frip setup agents --pr`
- **THEN** the pull request adds an `AGENTS.md` that imports `common.md`, `tdd.md`, `openspec.md` and `python.md`, and stays open

#### Scenario: AGENTS.md there
- **WHEN** `timbuktu` has an `AGENTS.md` without imports and the user runs `frip setup agents --pr`
- **THEN** its `AGENTS.md` is unchanged, the pull request's text lists the imports to add, and it stays open

#### Scenario: Skill in the old place
- **WHEN** an instance has its own `.claude/skills/tdd/SKILL.md` as a plain file
- **THEN** the setup replaces the folder with the link to `.agents/skills/tdd`, and names the file it removes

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
