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
The agents units, held by component `.` for the whole instance, SHALL be `common`, `go`, `python`, `rust`, `swift`, `typescript`, `cli`, `django`, `fastapi`, `starlette`, `htmx`, `browser-extension`, `tdd`, `openspec`, `troglodyte`, `ponytail`, `deai` and `share-improvement`. A unit SHALL be its rule `.agents/rules/<name>.md` and, where it has them, its skills in `.agents/skills/` with their links in `.claude/skills/`, and its hooks in `.claude/hooks/`. Its rule makes it exist or, without one, its `SKILL.md`.

#### Scenario: Skill with its rule and hook
- **WHEN** an instance has `.agents/rules/tdd.md`, `.agents/skills/tdd/SKILL.md`, `.agents/skills/tdd/references/more.md`, the link `.claude/skills/tdd` and `.claude/hooks/check-tdd.sh`
- **THEN** all five belong to the unit `agents/tdd`

#### Scenario: Hook without a skill
- **WHEN** an instance has `.agents/rules/common.md` and `.claude/hooks/check-branch-name.sh`
- **THEN** both belong to the unit `agents/common`

#### Scenario: Skill without a rule
- **WHEN** an instance has `.agents/skills/share-improvement/SKILL.md` and the link `.claude/skills/share-improvement`
- **THEN** both belong to the unit `agents/share-improvement`, and no issue asks for an import or a hook

#### Scenario: Skill of the repository
- **WHEN** `luthor` has `.claude/skills/next-priority-issue/SKILL.md`
- **THEN** the file belongs to no unit

#### Scenario: Status line
- **WHEN** an instance has `.claude/hooks/troglodyte-statusline.sh`
- **THEN** the file belongs to no unit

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
When the instance has no `AGENTS.md`, `frip update agents` SHALL add one with an import for the rule of each unit the instance then has and should have. When it has no `CLAUDE.md`, it SHALL add one that imports `AGENTS.md`. When it has no `.claude/settings.json`, it SHALL add one that runs the units' hooks. It SHALL NOT change a `CLAUDE.md` or a `.claude/settings.json` that is there: it SHALL print what is missing and, with `--pr`, put it in the pull request's text and leave the pull request open.

#### Scenario: First AGENTS.md
- **WHEN** `yarkie` has no `AGENTS.md`, has a Python component, and the user runs `frip update agents --pr`
- **THEN** the pull request adds an `AGENTS.md` that imports `common.md`, `tdd.md`, `openspec.md` and `python.md`, and stays open

#### Scenario: AGENTS.md there
- **WHEN** `timbuktu` has an `AGENTS.md` without imports and the user runs `frip update agents --pr`
- **THEN** its `AGENTS.md` is unchanged, the description lists the imports to add, and the pull request stays open

#### Scenario: Settings there
- **WHEN** an instance has a `.claude/settings.json` that runs no hook, and `frip update --pr` adds `agents/tdd`
- **THEN** that file is unchanged, the pull request's text has the hook to add, and it stays open

#### Scenario: Skill in the old place
- **WHEN** an instance has its own `.claude/skills/tdd/SKILL.md` as a plain file
- **THEN** the update replaces the folder with the link to `.agents/skills/tdd`, and names the file it removes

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

### Requirement: Who should have which agents unit
An instance SHALL be expected to have a unit named after a language when one of its components is in that language, and each of the units `cli`, `django`, `fastapi`, `starlette`, `htmx` and `browser-extension` when one of its components has the tag of that name. It SHALL be expected to have every other unit always.

#### Scenario: FastAPI app
- **WHEN** the hub has versions of every agents unit, and `music-tools` has one component, in Python and declared with the tags `fastapi`, `starlette` and `htmx`, and none of the units
- **THEN** `fastapi`, `starlette`, `htmx` and `python` are among the units it is missing, and `django` is not

#### Scenario: Command line with a web page
- **WHEN** the hub has versions of every agents unit, and `miyagi` has one component, in Python and declared with the tags `cli`, `starlette` and `htmx`, and none of the units
- **THEN** `cli`, `starlette`, `htmx` and `python` are among the units it is missing, and neither `django` nor `fastapi` is

#### Scenario: Browser extension
- **WHEN** the hub has versions of every agents unit, `anklipper` has a component in TypeScript with `wxt.config.ts`, `site` has one in TypeScript without tags, and neither has any of the units
- **THEN** `browser-extension` is among the units `anklipper` is missing, and not among those `site` is missing

### Requirement: Agents units reported as missing
`frip status` SHALL list an agents unit as missing, under component `.`, from every instance that should have it, does not, and does not declare it under `not_needed`, when the hub has a version of it. "Who should have which agents unit" says which units an instance should have.

#### Scenario: Language and tag
- **WHEN** the hub has versions of every agents unit, and `timbuktu` has one component, in Go with the tag `cli`, and none of the units
- **THEN** `go` and `cli` are among the units it is missing, and `python` is not

#### Scenario: Two languages
- **WHEN** the hub has versions of every agents unit, and `nutrisho` has a component in Python, one in TypeScript, and none of the units
- **THEN** `python` and `typescript` are among the units it is missing, and `rust` is not

#### Scenario: Nothing declared
- **WHEN** `miyagi`'s component `.` is declared `{}`, and nothing in its files gives it a tag
- **THEN** `cli` is not listed as missing

#### Scenario: Not needed
- **WHEN** `gotofritz.github.io` declares `not_needed: { .: [agents/tdd] }`
- **THEN** `tdd` is not listed as missing from it

#### Scenario: Django app
- **WHEN** the hub has versions of every agents unit, `crm-jobs` has a component in Python with the tag `django`, `yarkie` has one in Python without tags, and neither has any of the units
- **THEN** `django` is among the units `crm-jobs` is missing, and not among those `yarkie` is missing

### Requirement: Imports of added rules
When `frip update` adds a unit with a rule to an instance whose `AGENTS.md` imports at least one file of `.agents/rules/`, it SHALL add the rule's import line, unless it is there, directly below the first run of such imports, written like the last of them, and SHALL change no other line. It SHALL name the added imports in the plan and in the pull request's description.

#### Scenario: Import added
- **WHEN** the `AGENTS.md` of `nutrisho` imports `common.md` to `django.md`, followed by its own text, and `frip update --pr` adds `agents/htmx`
- **THEN** the pull request adds `@.agents/rules/htmx.md` below the import of `django.md`, changes nothing else in that file, and its description names the import

#### Scenario: Several rules
- **WHEN** `frip update` adds `agents/cli`, `agents/starlette` and `agents/htmx` to `miyagi`
- **THEN** `AGENTS.md` gets three import lines

#### Scenario: Imports in a list
- **WHEN** the imports in `AGENTS.md` start with `- `, and its lines end with CRLF
- **THEN** so does the new one

#### Scenario: Import there already
- **WHEN** `AGENTS.md` already imports the rule that is added
- **THEN** it is unchanged

#### Scenario: Example further down
- **WHEN** `AGENTS.md` has its imports at the top and an example with an import further down
- **THEN** the new line goes below the ones at the top

### Requirement: AGENTS.md without imports
When `AGENTS.md` imports no file of `.agents/rules/`, or is a link, `frip update` SHALL NOT change it. It SHALL print the import lines of the rules it adds and, with `--pr`, put them in the pull request's description and leave the pull request open.

#### Scenario: AGENTS.md is a link
- **WHEN** `AGENTS.md` is a link to `CLAUDE.md`, and a rule is added
- **THEN** both are unchanged, and frip prints the import
