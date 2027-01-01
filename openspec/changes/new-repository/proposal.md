# Create a repository with the shared units

## Why

A new repository gets its shared files in many steps today: `git init`, a manifest, `frip discover`, then `frip setup` once for each strand, each on a branch of its own. Made one after another from the same commit, those branches conflict in `.fripouille.yml`. And frip offers the files of a language only once there is code in it, so an agent that writes the first code does so without the rules, the hooks and the linters (#17).

## What Changes

- **`frip new`** makes a repository in the root with every unit it should have, in one first commit:

  ```console
  $ frip new other-tool go/cli
  ~/work/other-tool gets 19 units for go/cli:
    agents/cli, agents/common, agents/deai, agents/go, ...
    with a first Makefile, AGENTS.md, README.md, ...
  created ~/work/other-tool

  next:
    1. put the first code in, for example with an agent and an app you have
    2. gh repo create other-tool --public --source . --push
    3. frip setup github
  ```

- **It asks for what is not given**: the name, the language, what the repository is for, and then the units, all ticked. Unticked ones are recorded as not needed.
- **The kind is said, not detected**, as there is no code yet: `go/cli`, `python/django-app`.
- **No code of an app is in it.** The user has an agent write it, from an app that is in use. The user guide gets a text to give to the agent.

Not part of this:

- Starters or templates with code. They were planned in #17 and are dropped: they are not real apps, so they only get better when someone remembers to bring improvements back. An app in use is the better example, and it is looked after anyway. The "patterns" planned there are dropped too.
- A skill for starting an app from another one. The text in the guide comes first. If it turns out to need more, that becomes a skill.
- Creating the repository on GitHub, and `github/settings`, which needs one (#113). `frip new` prints the commands.
- Rules for logging, configuration and how each kind of app behaves (#114). They are units like the others, so `frip new` brings them once they exist.

## Capabilities

### New Capabilities

- `new`: making a repository with the units it should have.

### Modified Capabilities

- `versions`: unticking a unit in `frip new` is a second way for frip to write `not_needed`.

## Impact

- `internal/setup`: planning every strand for one repository without code, from a given language and function.
- `internal/gitx`: a writer for a new repository.
- A new package that puts these together with `store`, `hub` and `instance`, and a thin command in `cli`, which asks. The checkbox list of `frip setup --pr` is used for units too.
- The user guide ("Seed a new repository" becomes "Start a new repository"), the glossary (**kind**) and the Architecture section.
- `copier-python-template` has no use after this, and can be archived.
