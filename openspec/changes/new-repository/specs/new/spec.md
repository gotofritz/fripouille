## ADDED Requirements

### Requirement: New command
`frip new <name> <kind>` SHALL make a git repository called `<name>`, with one commit on the branch `main` and nothing left uncommitted. The commit SHALL hold the units a repository of that kind should have, their first files, and a `.fripouille.yml` that records both. It SHALL hold no code of an app, and no manifest.

#### Scenario: Go command line
- **WHEN** the store has every unit and the user runs `frip new other-tool go/cli`
- **THEN** `other-tool` is a git repository with one commit and no changes, with `mk/go.mk`, `.golangci.yml`, `.github/workflows/ci-go.yml` and `.agents/rules/cli.md`, and without `go.mod`

#### Scenario: First code
- **WHEN** a `go.mod` and a `cmd/other-tool/main.go` are then committed
- **THEN** `frip status` lists no unit as missing but `github/settings`, and `tooling/dependabot`

### Requirement: Kind
A kind SHALL be a language frip detects, alone or followed by `/` and a known function, or `none` for a repository without code. For any other, frip SHALL exit with a non-zero status and name the languages and functions there are. `.fripouille.yml` SHALL declare the function for component `.`, and no component when the kind is `none`.

#### Scenario: Django
- **WHEN** the kind is `python/django-app`
- **THEN** the repository gets `make/python`, `agents/python` and `agents/django`, and declares `.: {function: django-app}`

#### Scenario: Language alone
- **WHEN** the kind is `rust` and the store has no `make/rust`
- **THEN** the repository gets `make/common` and `agents/rust`, declares `.: {function: unknown}`, and a note says that the store has no `make/rust`

#### Scenario: No code
- **WHEN** the kind is `none`
- **THEN** the repository gets only the units for every repository

#### Scenario: Unknown function
- **WHEN** the user runs `frip new x go/webapp`
- **THEN** nothing is made, and the error names the functions

### Requirement: Questions
On a terminal, `frip new` SHALL ask for the name, the language and the function that are not given, showing the known ones, and then list the units it would add, with numbered checkboxes, all ticked. Numbers, `all`, `none` and Enter SHALL work as in "Ticking and unticking" of `frip setup`. Ending the input SHALL make nothing.

#### Scenario: Nothing given
- **WHEN** the user runs `frip new` on a terminal, enters `other-tool`, `go` and `cli`, and presses Enter at the list
- **THEN** the result is that of `frip new other-tool go/cli` with every unit

#### Scenario: Changed mind
- **WHEN** the user presses Ctrl-D in the list
- **THEN** there is no `other-tool` folder, and the hub is as it was

### Requirement: Units left out
A unit that the user unticks, or names in `--without`, SHALL NOT be added, and SHALL be recorded under `not_needed` for component `.`. `--without` SHALL refuse a unit that the repository would not get, and name those it would.

#### Scenario: Flag
- **WHEN** the user runs `frip new other-tool go/cli --without docs/license,github/release-go`
- **THEN** neither unit is there, and both are under `not_needed`

### Requirement: New without a terminal
Without a terminal, or with `--yes`, `frip new` SHALL ask nothing and add every unit that `--without` does not name. When the name or the kind is missing, it SHALL exit with a non-zero status and show the whole command.

#### Scenario: Kind missing
- **WHEN** an agent runs `frip new other-tool` without a terminal
- **THEN** nothing is made, and the error shows `frip new other-tool <language>/<function>` with the known values

### Requirement: Which units
frip SHALL add the store's latest version of every unit that `frip setup` would add to a repository of that kind, for every strand, in the same way. It SHALL leave out units that need something on GitHub to work, and units that it works out from files that are not there yet, and SHALL say how to get them. A unit the store lacks SHALL be left out with a note.

#### Scenario: Settings
- **WHEN** the store has `github/settings` and `github/pr-title`
- **THEN** the repository has `github/pr-title`, and the next steps have `frip setup github`

#### Scenario: Settings in the Makefile
- **WHEN** `mk/go.mk` cannot do without `BIN`
- **THEN** the first `Makefile` has the commented `BIN` line, and the next steps name it

### Requirement: Names
The name SHALL start with a lower-case letter or a digit, and have only lower-case letters, digits, dots, hyphens and underscores. frip SHALL refuse any other, with the rule.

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
`frip new` SHALL make no network request. It SHALL end by printing what to do next, in this order: put the first code in, create the repository on GitHub, run `frip setup github`.

#### Scenario: Offline
- **WHEN** there is no network
- **THEN** `frip new other-tool go/cli` works, and prints `gh repo create other-tool --public --source . --push`
