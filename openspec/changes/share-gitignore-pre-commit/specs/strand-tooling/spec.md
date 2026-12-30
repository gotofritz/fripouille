# strand-tooling Delta

## MODIFIED Requirements

### Requirement: Tooling files
The tooling strand SHALL include every `ruff.shared.toml`, `.ruff.toml`, `ruff.toml` and `.golangci.yml` in the instance, outside the folders `frip status` skips, and the `.gitignore` and `.pre-commit-config.yaml` in its top folder.

#### Scenario: Files of a component
- **WHEN** `nutrisho` has a Python component `server` with `.ruff.toml` and `ruff.shared.toml`
- **THEN** the `tooling` strand lists both under `server`

#### Scenario: Settings in pyproject.toml
- **WHEN** an instance has a `pyproject.toml` with a `[tool.ruff]` table
- **THEN** `pyproject.toml` is not listed under the `tooling` strand

#### Scenario: Other .gitignore
- **WHEN** an instance has `.gitignore` and `infra/.gitignore`
- **THEN** the `tooling` strand lists the first only

### Requirement: Tooling units
The tooling units SHALL be `ruff`, made of the file `ruff.shared.toml`, and `golangci-lint`, made of the file `.golangci.yml`, each held by the component whose folder has the file; and `gitignore` and `pre-commit`, each made of a block in `.gitignore` and `.pre-commit-config.yaml`, held by component `.` whatever components the instance has.

#### Scenario: Shared file and own file
- **WHEN** a component has `ruff.shared.toml` and `.ruff.toml`
- **THEN** the unit `tooling/ruff` is made of `ruff.shared.toml` only

#### Scenario: File without a block
- **WHEN** an instance has a `.gitignore` with no markers
- **THEN** it does not have the unit `tooling/gitignore`

#### Scenario: Not a unit
- **WHEN** the user runs `frip adopt tooling eslint`
- **THEN** frip exits with a non-zero status naming the four units, and nothing changes

### Requirement: Missing tooling units
`frip status` SHALL list a tooling unit as missing from every component that should have it, when neither the component nor a component folder above it has it, the component does not declare it under `not_needed`, and the hub has a version of it. A component in Python should have `ruff`, and one in Go `golangci-lint`, whether or not it has any file of the strand. Every instance should have `gitignore` and `pre-commit`, under component `.`.

#### Scenario: Settings in pyproject.toml only
- **WHEN** the hub has a version of `tooling/ruff`, and `music-tools` is in Python and has its ruff settings in `pyproject.toml`
- **THEN** `ruff` is listed as missing for `music-tools`

#### Scenario: Another language
- **WHEN** the hub has versions of `ruff` and `golangci-lint`, and `luthor` is in Swift
- **THEN** neither is listed as missing for `luthor`

#### Scenario: No code yet
- **WHEN** the hub has a version of `tooling/gitignore`, and an instance has no component in any language and no block
- **THEN** `gitignore` is listed as missing for its component `.`

#### Scenario: Not needed
- **WHEN** `yarkie` declares `not_needed: { tools: [tooling/ruff] }` and has no `ruff.shared.toml`
- **THEN** `ruff` is not listed as missing for `tools`

## ADDED Requirements

### Requirement: Blocks
A block SHALL be the lines between a line `# frip:begin <unit key>` and the next line `# frip:end <unit key>` with the same key, each alone on its line, with any indentation. frip SHALL change nothing outside a block when it updates one.

#### Scenario: Update
- **WHEN** version 2 of `tooling/gitignore` adds `.envrc`, and `a` has version 1 with `output/` below its block, and the user runs `frip update`
- **THEN** `a`'s block has `.envrc`, and the rest of its `.gitignore` is byte for byte as it was

#### Scenario: Edit inside the block
- **WHEN** `a` has changed a line inside its block
- **THEN** `frip status` reports `gitignore` as `modified`

#### Scenario: Edit on both sides
- **WHEN** `a` and version 2 changed the same line of the block
- **THEN** `frip update` reports the conflict with its line in `a`'s file, and leaves the file as it is

#### Scenario: Adopting a block
- **WHEN** the user runs `frip adopt tooling gitignore` and `.gitignore` has a committed block
- **THEN** the lines of the block become the next version

### Requirement: Broken markers
When a file has a marker without its other half, or two blocks with the same key, `frip status` SHALL report an issue naming the file and the marker, and `frip setup`, `frip adopt` and `frip update` SHALL leave that file alone and say why.

#### Scenario: End deleted
- **WHEN** `a`'s `.gitignore` has `# frip:begin tooling/gitignore` and no end
- **THEN** its `issues` name `.gitignore` and the missing end, and `frip update` does not change the file

### Requirement: Putting a block in a file
When `frip setup tooling` adds a block unit, it SHALL put the block at the top of `.gitignore`, and directly below the line `repos:` of `.pre-commit-config.yaml` with the indentation of the items there. Where the file does not exist it SHALL make one with the block. It SHALL change no line that is there. With `--pr`, the pull request SHALL stay open, and its text SHALL say to take out what the block repeats, naming the hooks that are in both.

#### Scenario: Own lines kept
- **WHEN** `podcast-creator` has a `.gitignore` with `output/` and no block, and the user runs `frip setup tooling gitignore --pr`
- **THEN** the branch's `.gitignore` is the block followed by the old file, unchanged

#### Scenario: Own exception wins
- **WHEN** the block has `.env`, and the repository's own lines have `!.env`
- **THEN** git does not ignore `.env`

#### Scenario: Hook in both
- **WHEN** `miyagi`'s `.pre-commit-config.yaml` has the hook `check-yaml`, as the block does
- **THEN** the pull request's text names `check-yaml` as one to take out

#### Scenario: No file
- **WHEN** `music-tools` has no `.pre-commit-config.yaml`
- **THEN** the branch has one with `repos:` and the block

#### Scenario: No place for the block
- **WHEN** a `.pre-commit-config.yaml` has `repos: []`
- **THEN** the file is unchanged, and frip prints the block to add
