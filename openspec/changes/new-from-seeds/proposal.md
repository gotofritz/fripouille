# Create a repository from a seed

## Why

A new Python repository starts from `copier-python-template`, and one of any other kind from nothing (#17). Copier is awkward here in two ways. One template for several kinds of app fills up with yes/no questions. And `copier update` merges the template into code that has moved on since, which ends in conflicts.

frip already brings and updates what repositories share. What is missing is the first code of an app, and one command that puts the two together.

## What Changes

- **A seed**: a small project that works, in a folder of a repository of the user's own. It has no template language, so it can be run and tested like any other project. A repository says in its `.fripouille.yml` which of its folders are seeds:

  ```yaml
  components:
    python-cli: {function: cli}
    go-cli: {function: cli}
  seeds: [python-cli, go-cli]
  ```

- **`frip new <seed> <name>`** makes a repository from one, in the root:

  ```console
  $ frip new python-cli other-tool
  created ~/work/other-tool from python-cli in seeds (commit 1a2b3c4)
    with 19 units: agents/cli version 1, agents/common version 5, ...
  to put it on GitHub, in that folder:
    gh repo create other-tool --public --source . --push
    frip setup github
  ```

  It copies the seed, puts the new name in place of `seed-app`, adds the units the repository should have, as `frip setup` does, and commits it all as one first commit. Then the repository is in the hub, and `frip update` keeps its units current.
- **`frip new`** alone lists the seeds.
- **The code is copied once.** The new repository does not record its seed, and no command compares or merges the two. A better seed is for the repositories that come after it.

Not part of this:

- Creating the repository on GitHub (#113). `frip new` prints the commands.
- Bringing an improvement of a seed to repositories that exist. The "patterns" planned in #17 are dropped: improvements are rare, and few repositories are of the same kind. An agent can be asked to make such a change.
- Questions and options in a seed. A different kind of app is another seed; anything else is added or deleted in the new repository.
- The seeds. They go in a repository of their own.
- One way to do logging and configuration in every app (#114). That is a shared rule, which `frip update` spreads. The seeds follow it, and `frip new` needs nothing for it.

## Capabilities

### New Capabilities

- `new`: seeds, listing them, and making a repository from one.

### Modified Capabilities

- `versions`: `.fripouille.yml` accepts `seeds`.

## Impact

- A new package for the command's work, above `scan`, `store`, `strand` and `setup`, and a thin command in `cli`.
- `internal/setup`: planning every strand for one new repository.
- `internal/gitx`: a writer for a new repository, which keeps the mode of files that can be run.
- `internal/instance`: the `seeds` key.
- The user guide ("Seed a new repository"), the glossary and the Architecture section.
- Later, `copier-python-template` can be archived.
