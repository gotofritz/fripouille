# Proposal

## Why

Agent setup is where the user's repositories drift most visibly. The
`tdd` skill was copied unchanged, Python examples included, into Go
projects, and only some copies were fixed. The user works with more
than one coding agent, so the survey must see every agent's files, not
just Claude's.

## What Changes

- New agents strand, selected with `frip survey --agents`.
- It covers shared files (`AGENTS.md`, `.agents/`, MCP config) and every
  common coding agent's files: Claude, Codex, Gemini, GitHub Copilot,
  Cursor, Windsurf, Cline, Roo, Continue, Amazon Q, Kiro, Junie,
  OpenCode and Aider.
- It never reads personal or generated files: `.local.` settings,
  Aider history, and agent cache, log and session folders.

### Decisions

Settled by the user: the agents strand covers all LLM vendors, not just
Claude Code.

## Capabilities

### New Capabilities

- `strand-agents`: which files belong to the agents strand across coding
  agents, which are never read, and its flag.

### Modified Capabilities

None.

## Impact

- New package `internal/strand/agents`, registered in `strand.All()`.
- No new dependencies.
- Depends on `add-make-strand` (strand framework). Independent of the
  terraform and github strands.
