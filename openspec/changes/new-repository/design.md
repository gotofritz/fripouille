# Design

## Context

`frip setup` plans one strand, for a repository that is there, from the languages it finds in the files. In an empty repository that declares `.: {function: cli}`, it offers no `make` unit and no unit of a language. So the shared files come after the first code, when an agent could have used them.

## Goals / Non-Goals

**Goals:** one command from nothing to a repository where an agent can start. The same units as `frip setup` would give, by the same rules.

**Non-Goals:** code of an app, GitHub, several components at once. A second component gets its units from `frip setup` once it is there.

## Decisions

### No starters

An earlier version of this proposal copied a small project, a "seed". It is dropped. A seed is not used by anyone, so it gets better only by extra work, and it goes stale like a template. Apps in use do not have that problem. What they have too much of, an agent can leave out, which a copy cannot.

frip calls no model. It prepares the repository, and the user starts the agent.

### Units first, then the code

The other order works already: write the code, then `frip discover` and `frip setup`. With the units first, the agent finds the rules in `AGENTS.md`, its hooks run, and `make qa` tells it when it is done.

### The kind is an argument, and the units are not

A list of units on the command line (`frip new make/go agents/cli ...`) was the other idea. A Go command line gets about 20, and which ones belong to it is what frip knows. The kind has the same form as the groups in `frip status`, and the list with checkboxes, or `--without`, takes units out.

What is left out goes under `not_needed`. Otherwise `frip status` would report it as missing on the first day.

### How setup gets the language

The planner takes the components from the scan. For a new repository it gets one component `.` with the language and function given, and no files. Nothing else in the planning changes.

The language is not written down. The first manifest shows it, and until then the units are there and recorded, so `frip update` keeps them current. Before that, `frip status` knows no language for the repository and compares it with no others.

### One commit

frip builds the repository in a hidden folder in the root, which `frip discover` does not enter. It plans each strand on top of the one before, so that the entries in `.fripouille.yml` add up. Last, it commits the final tree without a parent, checks it out and renames the folder. Nothing half done is ever seen under the new name.

The commit has the fixed `frip` author, as all that frip makes.

### GitHub comes after the first code

`ci-go` fails in a repository without `go.mod`, and `ci-python` in one without `uv.lock`, on purpose: nothing was checked. And once `github/settings` is applied, `main` takes pull requests only. So the next steps put the code first, then GitHub, then the settings.

`gh repo create` is printed with `--public`, because the settings refuse a private repository.

### The text for the agent

In the user guide, not printed by frip:

> Read `~/work/timbuktu`. Start an app here that is built the same way: layout, commands, configuration, tests. Leave out everything about what timbuktu does. Copy no data, secrets or history. Follow `AGENTS.md`, fill in the `Makefile` and the documents, and stop when `make qa` passes.

## Risks / Trade-offs

- [The agent copies what was a mistake, or belongs to the other app] → the shared rules win over the example, and #114 makes them say more. The user reviews the first code as any other.
- [`make qa` fails until there is code] → expected, and the next steps say that code comes first.
- [Dependabot's block is worked out from files that are not there] → `frip setup tooling` or `frip update` adds it later.

## Migration Plan

1. After the merge, make the next real project with it, and adjust the text for the agent.
2. Archive `copier-python-template`.
