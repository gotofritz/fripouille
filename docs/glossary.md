# Glossary

The words frip, its specs and its code use, with one meaning each. The specs
(`openspec/specs/`) are the authority on behaviour; this page only fixes the
vocabulary.

## Places

| Term | Meaning |
|---|---|
| **root** | the folder frip looks under for projects: `--root`, else the hub's `root` (set by `frip init`), else the current folder |
| **config** | `~/.config/fripouille/fripouille.yml` (or under `$XDG_CONFIG_HOME`): optional settings the user writes by hand (`store`, `root_subpath`, `max_depth`). Only `frip init` writes it, when the store is moved |
| **hub** | frip's own record, `hub.yml` at the top of the store: the `root`, the instances it knows, the `ignored` list and the unit versions. Committed by frip, editable by hand (commit your edits) |
| **store** | the git repository frip owns, `~/.local/share/fripouille` by default, holding the hub and every unit version's content. Created by `frip init` |
| **ignored list** | the hub's `ignored`: absolute or `~/` paths, with wildcards, that frip leaves out wherever they appear. The only ignore list |

## Repositories

| Term | Meaning |
|---|---|
| **project** | a folder discover finds under the root: one holding `.git`, or one named `root_subpath`. Named by its path relative to the root, without the `root_subpath` segment |
| **root_subpath** | a folder name that marks a project in worktree layouts, such as `main` in `project1/main/` |
| **skipped** | a folder under the root with no project inside it within `max_depth` |
| **instance** | a project frip knows: it has a `.fripouille.yml` and is listed in the hub |
| **instance file** | a repository's own `.fripouille.yml`, declaring the tags of its components, which unit versions they have and which units they do without |
| **copy** | an instance's folder on your machine, compared with the default branch on GitHub: `current`, `behind` (what is checked out lacks its latest commit) or `unchecked`. `frip status --pull` brings those that are behind up to date |
| **status** | how discover reports a project: `known` (has a `.fripouille.yml`), `new` (has none), `created` (frip just wrote one) or `waiting` (the file is in a pull request that is not merged and pulled yet) |

## Inside a repository

| Term | Meaning |
|---|---|
| **component** | a folder inside a project with its own manifest (`go.mod`, `package.json`, `pyproject.toml`, `Package.swift`, `Cargo.toml`, a Lean lakefile, an Xcode project, Terraform files). The project root can be one |
| **manifest** | the file that makes a folder a component |
| **language** | what a component is written in: go, python, typescript, javascript, swift, rust, lean, terraform |
| **tool** | a package manager or build tool a component uses: uv, pnpm, make, docker, ... |
| **tag** | one thing that a component is: `app`, `browser-extension`, `cli`, `django`, `fastapi`, `htmx` or `starlette`. It can have several. Detected from files, or declared in the instance file, where the list replaces the detected ones. frip knows a tag only when a unit is for it |
| **evidence** | the files that gave a component's languages, tools and detected tags away |

## Keeping repositories in sync

| Term | Meaning |
|---|---|
| **strand** | one kind of engineering config frip understands. make, github, agents, tooling and docs |
| **fingerprint** | a hash of a file's, target's or unit's content, with line endings normalised, so equal content compares equal across repositories |
| **variant** | one distinct fingerprint of the same file path or target across the components of a group |
| **group** | the components with the same languages, keyed by them (`go`, `python+typescript`); only components in the same group are compared |
| **target** | a named rule in a Makefile or `.mk` file, with its recipe, the comments above it and its `##` help |
| **shared include** | a file `mk/<name>.mk` in a component, named `common` or after a language, with its helper files in `mk/<name>/`. Kept the same in every repository; the repository's settings and own targets stay in its `Makefile` |
| **shared target** | a target that comes from a shared include, in the component's folder or in one above it that its Makefile includes |
| **override** | a repository's own definition of a target its shared include also has. A line with only prerequisites (`qa: scenarios`) adds to the shared target and is not an override |
| **required target** | a target every component of some languages should have: `help`, `qa`, `lint`, `test` everywhere; `install` for go, rust, swift |
| **required document** | what a repository writes itself for the people who use it, with a key such as `docs/user-guide`: `README.md`, and for one with code the two guides, and a screenshot and a link to the changelog in the README |
| **local target** | a target that is neither shared nor required: listed, never compared |
| **unit** | the piece of a strand that is versioned as a whole, keyed `<strand>/<name>`; for make, a shared include with its helper files (`make/go`); for github, the **settings unit** and each shared workflow, such as `github/pr-title`; for agents, a rule, a skill and hooks that belong together; such as `agents/tdd`; for tooling, one tool's shared settings (`tooling/ruff`); for docs, `docs/contributing` and `docs/license`. A single target, a `Makefile` and other `.mk` files are never units |
| **block** | a unit that is some lines in a file of the repository's own, between `# frip:begin <unit>` and `# frip:end <unit>`: `tooling/gitignore`, `tooling/pre-commit`. It belongs to the whole repository and is recorded under component `.` |
| **computed block** | a block whose lines frip works out for each repository, instead of taking them from a version: `tooling/dependabot`. It is never adopted or recorded, and is `current` or `behind` |
| **rule** | a file `.agents/rules/<name>.md` with instructions for coding agents that hold in every repository, or in every one with a language or tag. A repository's `AGENTS.md` imports it with a line `@.agents/rules/<name>.md` |
| **skill** | a folder `.agents/skills/<name>/` with a `SKILL.md`, which a coding agent reads when it needs it. `.claude/skills/<name>` is a link to it |
| **hook** | a script in `.claude/hooks/` that Claude Code runs at set moments, as `.claude/settings.json` says |
| **settings unit** | `github/settings`: the Terraform module in `infra/` with a repository's GitHub settings, and the workflow that applies it. It belongs to the whole repository and is recorded under component `.`; `infra/main.tf` is the repository's own |
| **setup** | what a unit needs on GitHub to work, besides its files: for the settings unit, two Actions variables, two secrets and a workflow run that applied it. `frip status` reports it as `working`, `incomplete`, `failing`, `never_applied` or `unchecked` |
| **version** | a unit's canonical content, numbered 1, 2, 3, ... per unit, kept in the store. Linear: no branches |
| **synced** | in the instance file, the version of each unit the repository last received or adopted |
| **not needed** | in the instance file (`not_needed`), a unit, a required target (`make/test`) or a required document (`docs/screenshot`) that a component does without on purpose, so it is not reported as missing |
| **not required** | in the instance file (`not_required`), a workflow that runs on every pull request and that the default branch does not wait for on purpose, so `frip status` does not name it |
| **missing unit** | a unit a component should have, that the hub has a version of or frip works out, and that is neither there nor declared as not needed |
| **mode** | how a unit is kept in a repository: `managed` (updated), `seeded` (written once) or `local` (never touched) |
| **doctor** | `frip doctor`: print the config, store, root and supported strands; runs without a store |
| **adopt** | `frip adopt <strand> <name>`: make a repository's committed unit the next version of it. With `--pr`, the unit as on GitHub's default branch, recorded in a pull request |
| **new** | `frip new <name> <language> [<tag>...]`: make a repository with a bare manifest, the units it should have and their starters, in one commit, and no code |
| **provision** | `frip provision`: give a repository the **settings unit** with what its **setup** needs: a workspace in HCP Terraform, and variables and secrets on GitHub. The files go on a new branch `frip/provision-<date>-<n>`, or with `--pr` in a pull request |
| **starter** | the first version of a file that is the repository's own, which `frip update`, `frip provision` and `frip new` write when there is none: a `Makefile`, `infra/main.tf` and `infra/imports.tf`, `AGENTS.md`, `CLAUDE.md` and `.claude/settings.json`, or the file that uses shared tool settings, such as `.ruff.toml` or `eslint.config.js`, and `pytest.toml`, `.coveragerc.toml` and `ty.toml` for Python, or `README.md` and the two guides. Never recorded or updated |
| **forget** | `frip forget`: stop managing a repository. Deletes its instance file, removes it from the hub and adds its folder to the ignored list; the files frip copied there stay. With `--pr`, the file is deleted in a pull request on GitHub |
| **update** | `frip update [<strand> [<unit>]]`: bring a repository's managed units to the latest versions with a 3-way merge of each file, and **add** its missing units with their starters, committed on a new branch `frip/update-<date>-<n>`, or with `--pr` in a pull request on GitHub |
