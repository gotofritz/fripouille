# Glossary

The words frip, its specs and its code use, with one meaning each. Where a
term names something not built yet, the change that adds it is given in
brackets. Specs (`openspec/specs/`) are the authority on behaviour; this
page only fixes the vocabulary.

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
| **instance file** | a repository's own `.fripouille.yml`, declaring what its components are for, and later which unit versions it has |
| **status** | how discover reports a project: `known` (has a `.fripouille.yml`), `new` (has none) or `created` (frip just wrote one) |

## Inside a repository

| Term | Meaning |
|---|---|
| **component** | a folder inside a project with its own manifest (`go.mod`, `package.json`, `pyproject.toml`, `Package.swift`, `Cargo.toml`, a Lean lakefile, an Xcode project, Terraform files). The project root can be one |
| **manifest** | the file that makes a folder a component |
| **language** | what a component is written in: go, python, typescript, javascript, swift, rust, lean, terraform |
| **tool** | a package manager or build tool a component uses: uv, pnpm, make, docker, ... |
| **function** | what a component is for: `cli`, `rest-server`, `spa`, `browser-extension`, `app`, `library`, `github-settings` or `unknown`. Detected from files, or declared in the instance file; a declaration wins, except `unknown` |
| **evidence** | the files that gave a component's languages, tools and function away |

## Keeping repositories in sync

| Term | Meaning |
|---|---|
| **strand** | one kind of engineering config frip understands. Today: make; later terraform, github, agents |
| **fingerprint** | a hash of a file's or target's content, with line endings normalised, so equal content compares equal across repositories |
| **variant** | one distinct fingerprint of the same file path or target across the components of a group |
| **group** | the components that share languages and function, keyed `<languages>/<function>` (`go/cli`, `typescript/browser-extension`); only components in the same group are compared |
| **target** | a named rule in a Makefile or `.mk` file, with its recipe, the comments above it and its `##` help |
| **required target** | a target every component of some languages and functions should have: `help`, `qa`, `lint`, `test` everywhere; `install` for go, rust, swift |
| **local target** | any other target: listed, never compared |
| **unit** | one syncable required item, keyed `<strand>/<languages>/<function>/<name>`; for make, a required target (`make/go/cli/test`). A whole Makefile and local targets are never units |
| **version** | a unit's canonical content, numbered 1, 2, 3, ... per unit, kept in the store. Linear: no branches |
| **synced** | in the instance file, the version of each unit the repository last received or adopted |
| **mode** | how a unit is kept in a repository: `managed` (updated), `seeded` (written once) or `local` (never touched) |
| **doctor** | `frip doctor`: print the config, store, root and supported strands; runs without a store |
| **adopt** | `frip adopt <strand> <item>`: make a repository's committed item (a make target) the next version of its unit |
| **update** | bring a repository's managed units to the latest versions with a 3-way merge, on a new branch [`add-update`] |
