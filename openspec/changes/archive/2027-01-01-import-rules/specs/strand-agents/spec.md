## ADDED Requirements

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

## MODIFIED Requirements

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
