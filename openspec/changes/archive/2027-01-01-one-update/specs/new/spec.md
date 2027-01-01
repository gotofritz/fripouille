## MODIFIED Requirements

### Requirement: First manifest
The manifest SHALL hold the name and what its language's tools cannot do without, and no dependency. It is the repository's own: frip SHALL NOT record or update it. For TypeScript, there SHALL also be the `tsconfig.json` that `frip update tooling` would write.

#### Scenario: Python
- **WHEN** the user runs `frip new other-tool python cli`
- **THEN** `pyproject.toml` has a `[project]` table with `name = "other-tool"` and `version = "0.1.0"`, and nothing else

#### Scenario: TypeScript
- **WHEN** the user runs `frip new other-tool typescript`
- **THEN** `package.json` has the name, `"private": true` and `"type": "module"`, and frip prints the `pnpm add` line for the shared settings, as `frip update tooling` does

### Requirement: Questions
On a terminal, `frip new` SHALL ask for the name and the language when they are not given, and for tags when no language was, showing the known ones, and then list the units it would add, with numbered checkboxes, all ticked. Numbers, `all`, `none` and Enter SHALL work as in "Ticking and unticking" of `frip update`. Ending the input SHALL make nothing.

#### Scenario: Nothing given
- **WHEN** the user runs `frip new` on a terminal, enters `other-tool`, `go` and `cli`, and presses Enter at the list
- **THEN** the result is that of `frip new other-tool go cli` with every unit

#### Scenario: Changed mind
- **WHEN** the user presses Ctrl-D in the list
- **THEN** there is no `other-tool` folder, and the hub is as it was

### Requirement: Which units
frip SHALL add what `frip update` would add to the repository with its manifest, in the same way, except the units left out.

#### Scenario: Settings
- **WHEN** the store has `github/settings` and `github/pr-title`
- **THEN** the repository has `github/pr-title`, and the next steps have `frip provision`

#### Scenario: Settings in the Makefile
- **WHEN** `mk/go.mk` cannot do without `BIN`
- **THEN** the first `Makefile` has the commented `BIN` line, and the next steps name it

### Requirement: Next steps
`frip new` SHALL make no network request. It SHALL end by printing what to do next, in this order: put the first code in, create the repository on GitHub and, when the store has `github/settings`, run `frip provision`.

#### Scenario: Offline
- **WHEN** there is no network
- **THEN** `frip new other-tool go cli` works, and prints `gh repo create other-tool --public --source . --push`
