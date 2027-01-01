# new Specification

## Purpose

`frip new` makes a repository with the shared files that one of its language and tags should
have, and no code, so that an agent or the user can start an app in it by the shared rules.

## Requirements

### Requirement: New command
`frip new <name> <language> [<tag>...]` SHALL make a git repository called `<name>`, with one commit on the branch `main` and nothing left uncommitted. The commit SHALL hold the manifest of its language, the units a repository with that language and those tags should have, their first files, and a `.fripouille.yml` that records both. It SHALL hold no code of an app.

#### Scenario: Go command line
- **WHEN** the store has every unit and the user runs `frip new other-tool go cli`
- **THEN** `other-tool` is a git repository with one commit and no changes, with `go.mod`, `mk/go.mk`, `.golangci.yml`, `.github/workflows/ci-go.yml` and `.agents/rules/cli.md`, and without a `.go` file

#### Scenario: Nothing missing
- **WHEN** the repository was made with every unit
- **THEN** `frip status` reports its language and tags, and no unit as missing but `github/settings`

### Requirement: Language and tags
The language SHALL be `go`, `javascript`, `python`, `rust`, `swift` or `typescript`, or `none` for a repository without code. After it, the user MAY give any number of known tags. For any other word, frip SHALL exit with a non-zero status and name the languages and tags there are. `.fripouille.yml` SHALL declare the tags for component `.`, as `{}` when there are none, and no component when the language is `none`, which takes no tags.

#### Scenario: Django
- **WHEN** the user runs `frip new shop python django htmx`
- **THEN** the repository gets `make/python`, `agents/python`, `agents/django` and `agents/htmx`, and declares `.: {tags: [django, htmx]}`

#### Scenario: Language alone
- **WHEN** the language is `rust`, there are no tags, and the store has no `make/rust`
- **THEN** the repository gets `agents/rust`, declares `.: {}`, and a note says that the store has no `make/rust`

#### Scenario: No code
- **WHEN** the language is `none`
- **THEN** the repository gets no manifest, and only the units for every repository

#### Scenario: Unknown tag
- **WHEN** the user runs `frip new x go webapp`
- **THEN** nothing is made, and the error names the tags

### Requirement: First manifest
The manifest SHALL hold the name and what its language's tools cannot do without, and no dependency. It is the repository's own: frip SHALL NOT record or update it. For TypeScript, there SHALL also be the `tsconfig.json` that `frip setup tooling` would write.

#### Scenario: Python
- **WHEN** the user runs `frip new other-tool python cli`
- **THEN** `pyproject.toml` has a `[project]` table with `name = "other-tool"` and `version = "0.1.0"`, and nothing else

#### Scenario: TypeScript
- **WHEN** the user runs `frip new other-tool typescript`
- **THEN** `package.json` has the name, `"private": true` and `"type": "module"`, and frip prints the `pnpm add` line for the shared settings, as `frip setup tooling` does

### Requirement: First go.mod
The module SHALL be `github.com/<owner>/<name>`, with the owner that most instances in the hub have on GitHub, or only the name when none has one. The `go` line SHALL be the highest among the top `go.mod` files of the instances in the hub. When there is none, frip SHALL leave the line out and say so in the next steps.

#### Scenario: Other Go repositories
- **WHEN** the hub has instances of `gotofritz`, whose `go.mod` files say `go 1.26.0` and `go 1.26.2`
- **THEN** the new `go.mod` has `module github.com/gotofritz/other-tool` and `go 1.26.2`

### Requirement: Questions
On a terminal, `frip new` SHALL ask for the name and the language when they are not given, and for tags when no language was, showing the known ones, and then list the units it would add, with numbered checkboxes, all ticked. Numbers, `all`, `none` and Enter SHALL work as in "Ticking and unticking" of `frip setup`. Ending the input SHALL make nothing.

#### Scenario: Nothing given
- **WHEN** the user runs `frip new` on a terminal, enters `other-tool`, `go` and `cli`, and presses Enter at the list
- **THEN** the result is that of `frip new other-tool go cli` with every unit

#### Scenario: Changed mind
- **WHEN** the user presses Ctrl-D in the list
- **THEN** there is no `other-tool` folder, and the hub is as it was

### Requirement: Units left out
A unit that the user unticks, or names in `--without`, SHALL NOT be added, and SHALL be recorded under `not_needed` for component `.`. `--without` SHALL refuse a unit that the repository would not get, and name those it would.

#### Scenario: Flag
- **WHEN** the user runs `frip new other-tool go cli --without docs/license,github/release-go`
- **THEN** neither unit is there, and both are under `not_needed`

### Requirement: New without a terminal
Without a terminal, or with `--yes`, `frip new` SHALL ask nothing and add every unit that `--without` does not name. When the name or the language is missing, it SHALL exit with a non-zero status and show the whole command.

#### Scenario: Language missing
- **WHEN** an agent runs `frip new other-tool` without a terminal
- **THEN** nothing is made, and the error shows `frip new other-tool <language> [<tag>...]` with the known values

### Requirement: Which units
frip SHALL add what `frip setup` without a strand would add to the repository with its manifest, in the same way, except the units left out.

#### Scenario: Settings
- **WHEN** the store has `github/settings` and `github/pr-title`
- **THEN** the repository has `github/pr-title`, and the next steps have `frip setup github`

#### Scenario: Settings in the Makefile
- **WHEN** `mk/go.mk` cannot do without `BIN`
- **THEN** the first `Makefile` has the commented `BIN` line, and the next steps name it

### Requirement: Names
The name SHALL start with a lower-case letter, and have only lower-case letters, digits, hyphens and underscores, and dots when the language is `none`. frip SHALL refuse any other, with the rule.

#### Scenario: Folder in a name
- **WHEN** the name is `../x`
- **THEN** nothing is made, and the error gives the rule

### Requirement: Where the repository goes
frip SHALL make the repository in the folder `<name>` of the hub's `root`, or in `<name>/<root_subpath>` when that is set, and SHALL record it in the hub. It SHALL refuse a folder `<name>` or an instance of that name that exists, and a hub without a `root`.

#### Scenario: Worktree layout
- **WHEN** `root_subpath` is `main` and the root is `~/work`
- **THEN** the repository is `~/work/other-tool/main`

#### Scenario: Folder exists
- **WHEN** `~/work/other-tool` exists, even empty
- **THEN** frip exits with a non-zero status, names it and changes nothing

### Requirement: All or nothing
When `frip new` fails or is interrupted before the repository is complete, it SHALL leave no folder with the new name and no entry in the hub. When only the hub cannot be written, the repository SHALL stay, and frip SHALL say to run `frip discover`.

#### Scenario: Store damaged
- **WHEN** a unit's content in the store does not match its fingerprint
- **THEN** frip exits with a non-zero status, and `~/work/other-tool` does not exist

### Requirement: Next steps
`frip new` SHALL make no network request. It SHALL end by printing what to do next, in this order: put the first code in, create the repository on GitHub and, when the store has `github/settings`, run `frip setup github`.

#### Scenario: Offline
- **WHEN** there is no network
- **THEN** `frip new other-tool go cli` works, and prints `gh repo create other-tool --public --source . --push`
