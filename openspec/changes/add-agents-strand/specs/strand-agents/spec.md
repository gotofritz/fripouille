# Spec Delta

## Purpose

The agents strand tells the survey which files in a project configure coding
agents of any vendor (instructions, skills, agents, commands, rules, hooks,
MCP servers), so agent setups can be compared across repositories.

## ADDED Requirements

### Requirement: Agents strand flag
`frip survey --agents` SHALL survey the agents strand. Combined with other strand flags, it SHALL survey the strands named.

#### Scenario: Agents only
- **WHEN** the user runs `frip survey --agents`
- **THEN** the report's `strands` is `[agents]`

### Requirement: Diverging skill copies are visible
When the same agent file path has different content across projects, the survey SHALL show each version as a separate variant under `by_strand.agents`.

#### Scenario: The tdd skill
- **WHEN** `.claude/skills/tdd/SKILL.md` is identical in `miyagi` and `timbuktu` but different in `fripouille`
- **THEN** under `by_strand.agents`, that path has two variants: one with `miyagi` and `timbuktu`, one with `fripouille`

### Requirement: Shared agent files
The agents strand SHALL include every file named `AGENTS.md`, `CLAUDE.md` or `GEMINI.md` anywhere in the project outside the directories the survey skips, every file under `.agents/` at the project root, and the MCP config files `.mcp.json` and `.vscode/mcp.json`.

#### Scenario: Shared instructions and skills
- **WHEN** a project has `AGENTS.md`, `services/api/AGENTS.md`, `.agents/skills/openspec/SKILL.md` and `.mcp.json`
- **THEN** its `agents` strand lists all four files

### Requirement: Vendor agent folders
The agents strand SHALL include every file under these folders at the project root: `.claude/`, `.codex/`, `.gemini/`, `.cursor/`, `.windsurf/`, `.clinerules/`, `.roo/`, `.continue/`, `.amazonq/`, `.kiro/`, `.junie/` and `.opencode/`.

#### Scenario: Several agents in one project
- **WHEN** a project has `.claude/skills/tdd/SKILL.md`, `.cursor/rules/go.mdc` and `.gemini/settings.json`
- **THEN** its `agents` strand lists all three files

### Requirement: Vendor agent files
The agents strand SHALL include these files at the project root: `.cursorrules`, `.windsurfrules`, `.clinerules` (as a file), `.roomodes`, `opencode.json` and `.aider.conf.yml`.

#### Scenario: Single-file rules
- **WHEN** a project has `.cursorrules` and `.windsurfrules`
- **THEN** its `agents` strand lists both files

### Requirement: GitHub Copilot files
The agents strand SHALL include `.github/copilot-instructions.md`, `*.instructions.md` files under `.github/instructions/`, `*.prompt.md` files under `.github/prompts/`, `*.chatmode.md` files under `.github/chatmodes/` and `*.md` files under `.github/agents/`.

#### Scenario: Copilot instructions and prompts
- **WHEN** a project has `.github/copilot-instructions.md`, `.github/instructions/go.instructions.md` and `.github/prompts/review.prompt.md`
- **THEN** its `agents` strand lists all three files

### Requirement: Personal and generated agent files are never read
The agents strand SHALL NOT list, read or fingerprint files whose name contains `.local.` (such as `.claude/settings.local.json` or `CLAUDE.local.md`), Aider history and cache files (`.aider.chat.history.md`, `.aider.input.history`, `.aider.tags.cache.*`), or files under a `cache`, `tmp`, `logs`, `sessions` or `history` folder inside a vendor agent folder.

#### Scenario: Local settings present
- **WHEN** a project has `.claude/settings.json`, `.claude/settings.local.json` and `CLAUDE.local.md`
- **THEN** its `agents` strand lists `.claude/settings.json` only

#### Scenario: Agent cache folder
- **WHEN** a project has `.gemini/tmp/session.json`
- **THEN** that file is not listed
