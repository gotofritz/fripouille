# strand-tooling Specification

## Purpose

The tooling strand tells frip which files in an instance configure its
development tools, which of them are shared and versioned as units, which
components should have each unit, and what makes a shared file used.

## Requirements

### Requirement: Tooling strand flag
`frip status --tooling` SHALL report the tooling strand. Combined with other strand flags, it SHALL report the strands named.

#### Scenario: Tooling only
- **WHEN** the user runs `frip status --tooling`
- **THEN** the report's `strands` is `[tooling]`

### Requirement: Tooling files
The tooling strand SHALL include every `ruff.shared.toml`, `.ruff.toml`, `ruff.toml` and `.golangci.yml` in the instance, outside the folders `frip status` skips.

#### Scenario: Files of a component
- **WHEN** `nutrisho` has a Python component `server` with `.ruff.toml` and `ruff.shared.toml`
- **THEN** the `tooling` strand lists both under `server`

#### Scenario: Settings in pyproject.toml
- **WHEN** an instance has a `pyproject.toml` with a `[tool.ruff]` table
- **THEN** `pyproject.toml` is not listed under the `tooling` strand

### Requirement: Tooling units
The tooling units SHALL be `ruff`, made of the file `ruff.shared.toml`, and `golangci-lint`, made of the file `.golangci.yml`. Each SHALL be held by the component whose folder has the file.

#### Scenario: Shared file and own file
- **WHEN** a component has `ruff.shared.toml` and `.ruff.toml`
- **THEN** the unit `tooling/ruff` is made of `ruff.shared.toml` only

#### Scenario: Not a unit
- **WHEN** the user runs `frip adopt tooling eslint`
- **THEN** frip exits with a non-zero status naming `golangci-lint` and `ruff`, and nothing changes

### Requirement: Missing tooling units
`frip status` SHALL list a tooling unit as missing from every component that should have it, when neither the component nor a component folder above it has it, the component does not declare it under `not_needed`, and the hub has a version of it. A component in Python should have `ruff`, and one in Go `golangci-lint`, whether or not it has any file of the strand.

#### Scenario: Settings in pyproject.toml only
- **WHEN** the hub has a version of `tooling/ruff`, and `music-tools` is in Python and has its ruff settings in `pyproject.toml`
- **THEN** `ruff` is listed as missing for `music-tools`

#### Scenario: Another language
- **WHEN** the hub has versions of both units, and `luthor` is in Swift
- **THEN** no tooling unit is listed as missing for `luthor`

#### Scenario: Not needed
- **WHEN** `yarkie` declares `not_needed: { tools: [tooling/ruff] }` and has no `ruff.shared.toml`
- **THEN** `ruff` is not listed as missing for `tools`

### Requirement: Shared ruff settings that are not used
For each component in Python that has `tooling/ruff`, `frip status` SHALL report an issue when the file ruff reads there does not have the line `extend = "ruff.shared.toml"`. That file is the first there is of `.ruff.toml` and `ruff.toml`. The issue SHALL name the file, or `.ruff.toml` when there is neither, and the line. frip SHALL NOT change the file.

#### Scenario: Line missing
- **WHEN** `server` has `ruff.shared.toml`, and a `.ruff.toml` without that line
- **THEN** the instance's `issues` name `server/.ruff.toml` and the line

#### Scenario: Line there
- **WHEN** `server/.ruff.toml` has `extend = "ruff.shared.toml"` and settings of its own
- **THEN** no issue is reported about it

#### Scenario: Settings still in pyproject.toml
- **WHEN** a component has `ruff.shared.toml`, neither `.ruff.toml` nor `ruff.toml`, and a `[tool.ruff]` table in `pyproject.toml`
- **THEN** the instance's `issues` name `.ruff.toml` and the line

### Requirement: Ruff starter
When `frip setup tooling` adds `tooling/ruff` to a component that has no `.ruff.toml`, no `ruff.toml` and no `[tool.ruff]` table in `pyproject.toml`, it SHALL add a `.ruff.toml` that extends the shared file. Otherwise it SHALL leave those files as they are, print the line that is missing and, with `--pr`, put it in the pull request's text and leave the pull request open.

#### Scenario: No ruff settings
- **WHEN** a Python component has no ruff settings and the user runs `frip setup tooling`
- **THEN** the new branch has `ruff.shared.toml`, and a `.ruff.toml` with `extend = "ruff.shared.toml"`

#### Scenario: Own .ruff.toml
- **WHEN** `crm-jobs` has a `.ruff.toml` that extends nothing and the user runs `frip setup tooling --pr`
- **THEN** its `.ruff.toml` is unchanged, the pull request's text has the line to add, and it stays open

#### Scenario: Settings that a new file would hide
- **WHEN** `music-tools` has a `[tool.ruff]` table and no `.ruff.toml`, and the user runs `frip setup tooling --pr`
- **THEN** no `.ruff.toml` is added, and the pull request's text says to move the table to a `.ruff.toml` with that line
