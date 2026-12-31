# Design

## Context

Dependabot reads one file at the top of the repository, which cannot start from another. Unlike `.gitignore`, its right content differs: the languages, their folders, and which files frip brought.

## Goals / Non-Goals

**Goals:** every repository gets updates by the same rules. Nobody maintains a list of shared files. A shared file is bumped in one repository only.

**Non-Goals:** understanding YAML. Checking entries that a repository wrote itself.

## Decisions

### A computed block, and not a version in the store

The rules are in frip's code, and the block follows from the repository. So it has no versions, no `synced` entry and nothing to adopt: it is right, or out of date.

Two simpler ways were looked at:

| Way | Why not |
|---|---|
| The same block everywhere, as for `.gitignore`, with every shared workflow in `exclude-paths` | The repositories where they start would leave them out too, so nobody would bump them. Four of 15 are such: fripouille, miyagi, luthor and anklipper |
| A first file, which is then the repository's own | Each new shared workflow means one more line to add by hand in every repository |

The price: a change to the rules is a change to frip, and not to a file. And an edit inside the block does not survive the next `frip update`, which shows it before it writes, as any update does.

### Where a shared file started

The hub says from which repository each version came. The one that version 1 came from is where the unit started. It stays the same when a later version is adopted from elsewhere.

### What is left out

- **Workflows**: with `exclude-paths`, by file. In Dependabot's source, the filter is applied when it lists the workflows, and paths start at the top of the repository.
- **Hooks in the block of `tooling/pre-commit`**: with `ignore`, by the address of the hook's repository, which is the name Dependabot gives it.
- **`infra/`**: the lock file and versions belong to `github/settings`, so the `terraform` entry is only where that unit started.

Dependabot reports an error when an entry finds no file. So there is no entry for Actions when every workflow is shared, as in three repositories without code, and none for pre-commit when every hook is.

### Which entries

| Ecosystem | When the component's folder has |
|---|---|
| `gomod` | `go.mod` |
| `uv` | `uv.lock` |
| `npm` | `package.json` |
| `swift` | `Package.swift` |
| `cargo` | `Cargo.toml` |

A table with one row each, by file and not by language: Python without `uv.lock` gets no entry.

### The repository's own entries

Two entries for the same ecosystem and folder are an error to Dependabot. frip looks outside the block for a `package-ecosystem:` line and the `directory:` of the same item, and leaves out its own entry. When it cannot tell the folder, as with `directories:`, it leaves out every entry of that ecosystem.

A repository with a full file therefore gets a short block, or none. The setup's pull request names the entries to delete to have frip's instead.

## Risks / Trade-offs

- [`exclude-paths` for workflows is read from Dependabot's source, as GitHub's pages do not mention Actions] → the first repository is the test: look at the first pull request before the others follow.
- [More pull requests: nine repositories get them for the first time] → grouped, weekly, and at most five open for each ecosystem, which is Dependabot's own limit.
- [An origin that is no longer worked on] → its shared files stay old. `frip status` cannot see that.

## Migration Plan

1. fripouille's own file gets the block in this pull request.
2. With the joint rollout, `frip setup tooling --pr` brings it to the others. In the five that have a file, take out the entries that the block then has.
