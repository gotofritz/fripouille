# Design

## Context

A repository has two kinds of files. frip brings the shared ones and keeps them current. The rest is the app's own, and changes with it. Copier treats both the same, which is where its conflicts come from.

This was tried by hand on copies: the Python template, made into a plain project without the files frip manages, went from 41 files to 32 and from 1,371 lines to 546. Copied, renamed, and set up with make, tooling, agents and docs, it passed `make qa`. The same has not been tried with Go or Django.

Two things got in the way. `frip setup` makes a branch for each strand, and branches made from the same commit conflict in `.fripouille.yml`. And frip cannot tell that a Python project is a command line, so `agents/cli` was missing.

## Goals / Non-Goals

**Goals:** one command from nothing to a repository that passes its own checks. Seeds that are tested as ordinary projects. No new work for repositories that exist.

**Non-Goals:** options in a seed, a link from a repository back to its seed, GitHub.

## Decisions

### A seed is a folder that a repository declares

`seeds` in `.fripouille.yml` needs no new setting on the machine: frip knows the repositories already, and the list moves with the files. The function comes from `components`, which is there too.

| Other way | Why not |
|---|---|
| One repository for each seed | Settings, workflows and updates for each of them, which is what makes several templates a burden |
| Seeds in the store | The store has no CI and no Dependabot, and its content is not edited by hand |
| A path in the config | One more thing to set on each machine, and it does not say which folders are seeds |
| A repository that is in use, as its own seed | Its features would have to be taken out each time |

### The word

"Starter" is taken: it is the first version of a file, such as a `Makefile`, that `frip setup` writes. The glossary gets **seed**. The mode `seeded` in `synced` is about units and does not change.

### One fixed name

Every seed is called `seed-app`, so there is nothing to declare and nothing to ask. The text is replaced wherever it is, also inside longer words, because `SeedAppConfig` has to change. It is unlikely to be there by accident.

A lock file has the name too. `uv lock --check` passed on one renamed in this way, also when the new name sorts to another place in the file.

The owner in a Go module path stays as it is in the seed, which is right for one user.

### The units come from the store, not from the seed

The seed has copies of its units, so that it works and is tested. They may be behind. So frip leaves them out, and adds what `frip setup` would. The new repository is then current on its first day, and there is one rule for which units it gets.

A new version could break a seed that has not had it yet. That shows in the seed's repository, where `frip update` brings it as to any other.

### One commit

`setup` plans one strand from a commit. `frip new` builds the repository in a hidden folder in the root: first the seed, then each strand on top of the one before, with the same planner. Last, it commits the final tree without a parent, checks it out, and renames the folder. So nothing half done is ever seen under the new name, and `frip discover` does not look into hidden folders.

The commits have the fixed `frip` author, as all that frip makes.

### No question first

Everything it makes is a new folder, which can be deleted. It refuses to touch one that is there. So it does not ask, and works the same without a terminal.

### Without `github/settings`

That unit needs a repository on GitHub, and reads its description and rules from there. The commands at the end finish the job. `gh repo create` is suggested with `--public`, because the settings refuse a private one.

## Risks / Trade-offs

- [Seeds repeat code, such as a logging setup in two Python ones] → accepted for a handful of seeds. A shared rule says how they behave (#114), so that they do not drift apart. An option is not a reason for another.
- [An improvement does not reach older repositories] → chosen. The user has an agent make the change where it is worth it.
- [A seed that must stand alone has its own `mk/common.mk`, next to one in the folder above] → `frip update` keeps both, and frip says so when a seed reaches outside.
- [A seed goes stale] → Dependabot and CI in its repository, as for any project.
- [The local copy of the seeds is behind GitHub] → frip prints the commit it used, and `frip status` reports the copy as behind.

## Migration Plan

1. This change, with small seeds made up for the tests.
2. A repository for the seeds, with a Python CLI made from `copier-python-template` and a Go CLI made from fripouille and timbuktu. Make a repository from each and run its `make qa`.
3. A Django seed, from crm-jobs.
4. Once a real project was made from the Python seed, archive `copier-python-template`.
