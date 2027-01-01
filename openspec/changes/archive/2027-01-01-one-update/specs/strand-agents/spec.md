## MODIFIED Requirements

### Requirement: Agents starters
When the instance has no `AGENTS.md`, `frip update agents` SHALL add one with an import for the rule of each unit the instance then has and should have. When it has no `CLAUDE.md`, it SHALL add one that imports `AGENTS.md`. When it has no `.claude/settings.json`, it SHALL add one that runs the units' hooks. It SHALL NOT change a file that is there: it SHALL print the lines that are missing and, with `--pr`, put them in the pull request's text and leave the pull request open.

#### Scenario: First AGENTS.md
- **WHEN** `yarkie` has no `AGENTS.md`, has a Python component, and the user runs `frip update agents --pr`
- **THEN** the pull request adds an `AGENTS.md` that imports `common.md`, `tdd.md`, `openspec.md` and `python.md`, and stays open

#### Scenario: AGENTS.md there
- **WHEN** `timbuktu` has an `AGENTS.md` without imports and the user runs `frip update agents --pr`
- **THEN** its `AGENTS.md` is unchanged, the pull request's text lists the imports to add, and it stays open

#### Scenario: Skill in the old place
- **WHEN** an instance has its own `.claude/skills/tdd/SKILL.md` as a plain file
- **THEN** the update replaces the folder with the link to `.agents/skills/tdd`, and names the file it removes
