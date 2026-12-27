# Design

## Context

What the 15 repositories have today:

| | State |
|---|---|
| `AGENTS.md` | 11 repositories. None in copier-python-template, events-calendar, gotofritz-joplin-clipper, yarkie |
| `tdd` | 10 repositories, 8 versions. Only the examples and commands really differ |
| TDD hook | 6 repositories, 6 versions: Go (2), Python, Rust, TypeScript (2) |
| `caveman` | 11 repositories, 3 versions |
| `ponytail` | griot, with hooks, and gotofritz.github.io, without |
| `deai` | music-tools and gotofritz.github.io, 2 versions |
| OpenSpec skills | fripouille, miyagi, luthor: identical, but for 5 more in luthor |
| Branch name hook | fripouille, miyagi, griot, nutrisho: identical |
| `.claude/settings.json` | 12 repositories, 10 versions |

frip versions whole files. The github strand already has what is needed: a table of units, each with a main file, a scope, and the languages it is for.

## Goals / Non-Goals

**Goals:** a rule is written once, in the layer it belongs to. Every coding agent can read the shared files, not only Claude Code.

**Non-Goals:** managing part of a file. A model call in frip.

## Decisions

### `AGENTS.md` imports shared files

```markdown
# AGENTS.md

Read these first. They apply here, and frip manages them: don't edit them here.

@.agents/rules/common.md
@.agents/rules/tdd.md
@.agents/rules/openspec.md
@.agents/rules/go.md
@.agents/rules/cli.md

## What this is
...
```

Claude Code expands `@` imports in an `AGENTS.md`, with paths relative to the file ([documentation](https://code.claude.com/docs/en/memory)). Other agents may not. For them the sentence above the list asks for the files to be read, which is weaker than having the text in front of them.

The repository's own text comes after the imports and wins: `common.md` says so.

Alternatives:

- *A marked block inside `AGENTS.md`, filled in by frip.* Works in every agent. But frip would have to version, compare and merge part of a file, and a change to a shared rule would touch the file the repository edits most.
- *`.claude/rules/`.* Loads without an import, and can be limited to some paths, but only Claude Code reads it.
- *A Claude Code plugin for the skills and hooks.* Claude only, and a second way of versioning beside frip's.
- *Rules in `~/.claude/`.* Cloud sessions do not have them.

### What goes in which layer

A sentence goes in the widest layer where it is true without an exception. A repository that differs says so in its own `AGENTS.md`.

- `common.md`: decision order, commits, branches, pull requests, failure policy, agent constraints. Branch names are `[<issue>-]<type>-<slug>`, as in fripouille, miyagi, griot and nutrisho. The `feature/<name>` form goes.
- `tdd.md`, `openspec.md`: when to use the skill, and that it is not optional. The change cycle moves to `openspec.md`.
- `go.md`, `python.md`, `rust.md`, `typescript.md`: tools, code rules, how tests are organised.
- `cli.md`: short at first. A command parses its input, calls a service and prints; it never waits for an answer without a terminal; results go to standard output and messages to standard error.

### One unit for a skill and what comes with it

| Unit | Rule | Skill | Hooks |
|---|---|---|---|
| `common` | `common.md` | | `check-branch-name.sh` |
| `go`, `python`, `rust`, `typescript`, `cli` | the file of that name | | |
| `tdd` | `tdd.md` | `tdd` | `check-tdd.sh` |
| `openspec` | `openspec.md` | `openspec`, `openspec-*` | |
| `caveman` | | `caveman`, `caveman-*`, `ultracave` | activate, config, mode tracker |
| `ponytail` | | `ponytail`, `ponytail-*` | activate, config, mode tracker |
| `deai` | | `deai` | |

The branch name hook belongs to no skill. It enforces a rule of `common.md`, so it travels with it.

### `tdd` has no variants

`SKILL.md` holds the method and no code. In `references/` are `go.md`, `python.md`, `rust.md`, `swift.md` and `typescript.md`, with the examples and commands, and what is needed only sometimes, such as fixing a bug. `SKILL.md` says when to read which ("When writing Go, read `references/go.md`"). An agent opens such a file only when it needs it, so the others cost nothing. Every repository has the same unit, and nutrisho, which is in Python and TypeScript, needs no special case.

`check-tdd.sh` works the same way: it picks the rule from the file's extension, and lets a language it does not know through. Today's exemptions become part of each language's rule. crm-jobs, music-tools and podcast-creator get the check for the first time.

### Skills live in `.agents/skills/`, with a link for Claude

This is how the OpenSpec skills are kept today: files in `.agents/skills/`, which other agents read, and a link in `.claude/skills/`. The other skills follow. frip writes only plain files now, so it must learn to read, store and write a link. A link is kept as a link, never followed, and one that leaves the repository is refused.

### frip checks the wiring, and does not edit it

`.claude/settings.json` holds the hooks, but also each repository's permissions, in one file. frip treats it as it treats a `Makefile`: it writes a first one, never changes one that is there, and says which lines are missing. The same goes for `AGENTS.md` and `CLAUDE.md`. Status looks for the text of the import, or of the script's path, and does not interpret the file.

### The status line goes

`caveman-statusline.sh` is not part of the unit. `caveman-activate.sh` asks for a status line at the start of each session when the settings have none, so the shared version drops that part. Otherwise every session would ask to put it back.

### Copies from elsewhere

- **OpenSpec** writes its own skills. To move to a new version: `openspec update` here, then `frip adopt`, then `frip update`.
- **caveman**: upstream's 5.1.0, not the older copy that most repositories have. Its levels are now skills: `caveman` and `ultracave` (left out: `megacave`, in Classical Chinese, and `caveman-compress`, whose scripts call a model). Its hooks need Node, so ours stay in bash and follow the new names. `SOURCE.md` beside the skill says what is copied.
- **ponytail**: griot's, with its hooks.

The hooks' tests stay in fripouille, as for `github/retry`.

## Moving a repository over

frip adds the files. The rest needs judgement, so an agent does it on the setup's pull request, which stays open:

1. Remove from `AGENTS.md` what the shared rules now say, and keep what differs
2. Add the imports
3. Run the hooks from `.claude/settings.json`, and remove the `statusLine`
4. Remove old copies, such as `.claude/skills/tdd.md` in music-tools and podcast-creator, and the hook tests

Order: fripouille, then miyagi, which is closest to it, then a Python repository that is not on OpenSpec, then the others.

## Risks / Trade-offs

- [An agent other than Claude Code skips the imports] → the sentence above them. If that proves too weak, a marked block can replace the imports and the shared files stay as they are.
- [A shared rule is wrong for one repository] → its own `AGENTS.md` wins, or `not_needed`.
- [A change to one language's TDD example reaches every repository] → a small pull request each, which merges by itself.
- [`cli` depends on a declared function] → miyagi and griot must declare theirs in `.fripouille.yml`.
- [luthor's `AGENTS.md` is 77 KB, mostly a map of its code] → not solved by sharing. Codex stops reading at 32 KB by default.
