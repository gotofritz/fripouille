# Design

## Context

`frip setup` plans one strand, for a repository that is there, from the languages it finds in the files. In an empty repository that declares `.: {tags: [cli]}`, it offers no `make` unit and no unit of a language. So the shared files come after the first code, when an agent could have used them.

## Goals / Non-Goals

**Goals:** one command from nothing to a repository where an agent can start. The same units as `frip setup` gives, by the same code.

**Non-Goals:** code of an app, GitHub, several components at once. A second component gets its units from `frip setup` once it is there.

## Decisions

### No starters

An earlier version of this proposal copied a small project, a "seed". It is dropped. A seed is not used by anyone, so it gets better only by extra work, and it goes stale like a template. Apps in use do not have that problem. What they have too much of, an agent can leave out, which a copy cannot.

frip calls no model. It prepares the repository, and the user starts the agent.

### Units first, then the code

The other order works already: write the code, then `frip discover` and `frip setup`. With the units first, the agent finds the rules in `AGENTS.md`, its hooks run, and `make qa` tells it when it is done.

### The language and tags are arguments, and the units are not

A list of units on the command line (`frip new make/go agents/cli ...`) was the other idea. A Go command line gets about 20, and which ones belong to it is what frip knows. The language and the tags are the words that frip already uses, and the list with checkboxes, or `--without`, takes units out.

What is left out goes under `not_needed`. Otherwise `frip status` would report it as missing on the first day.

### A bare manifest

`frip setup` finds the language in the manifest. So `frip new` writes one, and everything after that is what happens in any repository: `setup`, `status`, `update` and Dependabot's block need no special case for one without code.

This was tried with frip as it is, with a manifest of a few lines for Go, Python, JavaScript, TypeScript, Rust and Swift. Each got what the store had for its language.

| Language | First manifest |
|---|---|
| `go` | `module` and `go` |
| `python` | `name` and `version` |
| `javascript` | `name`, `private`, `type` |
| `typescript` | the same, and `tsconfig.json`, without which it would be JavaScript |
| `rust` | `name`, `version`, `edition` |
| `swift` | tools version and `name` |

It is kept this small so that there is next to nothing to maintain. What goes stale is a version number, and the one that changes often, Go's, comes from the user's other repositories. frip runs no `uv init` or `go mod init`, as it runs nothing but `git` and `gh`.

A manifest does not show what an app will be, so the tags are declared. Without any, `.fripouille.yml` has `.: {}`, and frip goes by the files once there are some.

### `frip setup` for every strand

`frip update` does not add what is missing, it brings what is there to the latest version. Adding is what `frip setup` does, one strand at a time. `frip new` needs all of them in one commit, and so does a repository that is there and new to frip: its branches, made one after another from the same commit, conflict in `.fripouille.yml`. So `frip setup` can be run without a strand, and `frip new` uses the same plan.

### One commit

frip builds the repository in a hidden folder in the root, which `frip discover` does not enter: the manifest first, then each strand on top of the one before, so that the entries in `.fripouille.yml` add up. Last, it commits the final tree without a parent, checks it out and renames the folder. Nothing half done is ever seen under the new name.

The commit has the fixed `frip` author, as all that frip makes.

### GitHub comes after the first code

The CI workflows run `make qa`, which has nothing to check yet, and `ci-python` fails on purpose without a `uv.lock`. And once `github/settings` is applied, `main` takes pull requests only. So the next steps put the code first, then GitHub, then the settings.

`gh repo create` is printed with `--public`, because the settings refuse a private repository.

### The text for the agent

In the user guide, not printed by frip:

> Read `~/work/timbuktu`. Start an app here that is built the same way: layout, commands, configuration, tests. Leave out everything about what timbuktu does. Copy no data, secrets or history. Follow `AGENTS.md`, fill in the `Makefile` and the documents, and stop when `make qa` passes.

## Risks / Trade-offs

- [The agent copies what was a mistake, or belongs to the other app] → the shared rules win over the example, and #114 makes them say more. The user reviews the first code as any other.
- [`make qa` fails until there is code] → expected, and the next steps say that code comes first.
- [Dependabot's block for Python is worked out from `uv.lock`, which is not there yet] → once it is, `frip status` reports the block, and `frip setup` or `frip update` puts it right.

## Migration Plan

1. After the merge, make the next real project with it, and adjust the text for the agent.
2. Archive `copier-python-template`.
