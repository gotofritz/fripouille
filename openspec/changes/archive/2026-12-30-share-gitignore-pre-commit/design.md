# Design

## Context

A unit is a set of whole files today. `status`, `adopt` and `update` read them, `setup` and `update` write them. git and pre-commit read one file each, at the top of the repository, and neither can include another.

## Goals / Non-Goals

**Goals:** a pattern or a hook is added once for all repositories. What a repository adds itself stays, byte for byte.

**Non-Goals:** taking duplicates out of the repository's own lines. Understanding YAML.

## Decisions

### Marked blocks, and not whole files

Whole files would lose lines that matter: `*.jsonl` in luthor, `output/` in podcast-creator, the hooks for the extension in nutrisho. The markers name the unit, so that a reader sees who owns the lines and a file could hold two blocks.

### A block is turned into a file at the edge

One function takes the block out of a file, and one puts a block into it. Everything between works on content as now: fingerprints, versions, three-way merge. The store has `units/tooling/gitignore/1/.gitignore`, with the lines between the markers.

### One `.gitignore` block for all languages

As with ruff's rules for frameworks: a pattern for another language matches nothing. Only names that no project uses for its own files go in. So `.venv/` and `node_modules/` do, and `build/`, `dist/`, `bin/`, `lib/`, `*.log` and `coverage/` do not.

A block of 29 patterns was tried on all 15 repositories: it matches none of the files they have committed.

### Hooks that work without the repository's own tools

The first block has the checks of `pre-commit-hooks` 6.0.0 that the repositories have in common, and `text-unicode-replacement-char`. pre-commit downloads them itself.

Tried on every file of the 15 repositories:

| Finding | Where |
|---|---|
| end of file or trailing spaces | 1 to 22 files in each, mostly vendored, licences or old documents |
| JSON with comments | yarkie's `.vscode/launch.json` |
| XML that is a template | the blog's `rss.xml` |

The hooks that check for line ends skip `.agents/` and `.claude/`: frip writes most of what is there, and a hook that changes a shared file makes it `modified`. Two of today's groups are left out: the three hooks about reStructuredText, which no repository has, and those for Python, which ruff covers.

A repository leaves out a file of its own with the `exclude:` at the top of its settings, which holds for every hook.

### frip puts the block in itself

The other way is to print the block and let the user paste it, as for `AGENTS.md`. But this is not one line, and it is needed in 15 repositories. frip adds lines and changes none, only on a new branch, and the pull request stays open.

For pre-commit it looks for a line `repos:` that starts at the margin, with nothing after it. Without one it prints the block instead. It writes the items with the indentation of the first one below that line.

### Repositories without pre-commit

They are listed as missing it, and `setup` makes the file. The user unticks a repository that should do without, which records it under `not_needed`.

### A strand with both kinds of unit

The two files belong to the whole repository, and the tooling strand to components. So a unit, and not only a strand, can say that it belongs to the repository. It is recorded under component `.`.

## Risks / Trade-offs

- [Someone edits inside the block] → it is `modified`, like any unit, and `frip adopt` can send it to the others.
- [`pre-commit autoupdate` changes a version in the block] → the same. This is also how a new version is meant to start.
- [Broken markers] → `status` reports them, and `update` leaves the file alone.
- [A hook runs twice, in the block and below it] → the pull request's text lists the hooks that are in both.

## Migration Plan

1. In this pull request, fripouille's own two files get their blocks. After the merge: `frip adopt tooling/gitignore tooling/pre-commit --pr`.
2. `frip setup tooling --pr` from the root. It covers component `.` of every repository; a component in a folder of its own is set up from there. Each pull request then needs its duplicates taken out.
