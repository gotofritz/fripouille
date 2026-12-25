# Design

## Context

Builds on the strand framework from `add-make-strand`. A strand only
answers `Includes(rel string) bool` and never opens files. See
`proposal.md` for why, and `specs/` for the exact paths.

## Goals / Non-Goals

**Goals:**

- Supporting a new agent is a data change plus a test case.
- Personal and generated files are excluded before anything is hashed.

**Non-Goals:**

- Understanding the files (skill frontmatter, MCP server lists). Those
  are later "units" changes.

## Decisions

### Rules as a table

The agents strand covers about fifteen vendors, so its rules are a
table, not a chain of `if`s:

```go
type rules struct {
    rootDirs      []string // ".claude", ".codex", ".gemini", ".cursor", …
    rootFiles     []string // ".mcp.json", ".vscode/mcp.json", ".cursorrules", …
    anywhereNames []string // "AGENTS.md", "CLAUDE.md", "GEMINI.md"
    globs         []string // ".github/instructions/**/*.instructions.md", …
    excludes      []func(rel string) bool
}
```

The table is built by a function (no package variable), and `Includes`
checks the excludes first, then the four include lists. Each row in the
spec has a test case, and each vendor has at least one.

### Overlap with the github strand

Copilot files live under `.github/` but belong here. The github strand
only matches workflows, actions, Dependabot, PR and issue templates and
`CODEOWNERS`, so the two strands never claim the same file. A test
checks this against a fixture holding both strands' files.

### Excludes run first

`.local.` files, Aider history and cache folders inside vendor folders
are rejected in `Includes`, so survey never opens them. That keeps
personal settings and possible secrets out of the walk entirely, not
just out of the report.

## Risks / Trade-offs

- [Agent vendors change their file layouts often] → table rows are cheap
  to add. Unknown files are simply not listed, which is a safe failure.
- [`.gemini/settings.json` and similar files can hold tokens] → only
  hashed, never output (the `survey` no-content requirement), and
  `.local.` variants are never read.
