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
The tooling strand SHALL include the files of every tooling unit, and the files of a repository's own that use them (`.ruff.toml`, `ruff.toml`, `.swiftlint.yml`, `tsconfig.json`, `eslint.config.js` and `vitest.config.ts`, the last two under any ending the tool reads), outside the folders `frip status` skips.

#### Scenario: Files of a component
- **WHEN** `nutrisho` has a Python component `server` with `.ruff.toml` and `ruff.shared.toml`
- **THEN** the `tooling` strand lists both under `server`

#### Scenario: Settings in pyproject.toml
- **WHEN** an instance has a `pyproject.toml` with a `[tool.ruff]` table
- **THEN** `pyproject.toml` is not listed under the `tooling` strand

### Requirement: Tooling units
The tooling units SHALL be `browser-extension`, `eslint`, `golangci-lint`, `ruff`, `swift-format`, `swiftlint` and `typescript`. `ruff` SHALL be made of the file `ruff.shared.toml` and `golangci-lint` of `.golangci.yml`; "Files of the Swift and TypeScript units" says what the others are made of. Each SHALL be held by the component whose folder has its first file.

#### Scenario: Shared file and own file
- **WHEN** a component has `ruff.shared.toml` and `.ruff.toml`
- **THEN** the unit `tooling/ruff` is made of `ruff.shared.toml` only

#### Scenario: Not a unit
- **WHEN** the user runs `frip adopt tooling prettier`
- **THEN** frip exits with a non-zero status naming the seven units, and nothing changes

### Requirement: Missing tooling units
`frip status` SHALL list a tooling unit as missing from every component that should have it, when neither the component nor a component folder above it has it, the component does not declare it under `not_needed`, and the hub has a version of it. It does not matter whether the component has any file of the strand. "Who should have which tooling unit" says which units a component should have.

#### Scenario: Settings in pyproject.toml only
- **WHEN** the hub has a version of `tooling/ruff`, and `music-tools` is in Python and has its ruff settings in `pyproject.toml`
- **THEN** `ruff` is listed as missing for `music-tools`

#### Scenario: Another language
- **WHEN** the hub has versions of every tooling unit, and `griot` is in Rust
- **THEN** no tooling unit is listed as missing for `griot`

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

### Requirement: Who should have which tooling unit
A component in Python SHALL be expected to have `ruff`, one in Go `golangci-lint`, one in Swift `swiftlint` and `swift-format`, and one in TypeScript `typescript` and `eslint`. A component with the function `browser-extension` SHALL be expected to have the unit `browser-extension` as well.

#### Scenario: Extension
- **WHEN** the hub has versions of every tooling unit, and `extension` is a browser extension in TypeScript with none of them
- **THEN** `browser-extension`, `eslint` and `typescript` are listed as missing for `extension`

#### Scenario: TypeScript that is no extension
- **WHEN** the hub has versions of every tooling unit, and `ui` is a web page in TypeScript with none of them
- **THEN** `eslint` and `typescript` are listed as missing for `ui`, and `browser-extension` is not

### Requirement: Files of the Swift and TypeScript units
These units SHALL be made of these files, the first of which makes the unit exist:

- `swiftlint`: `swiftlint.shared.yml`, `Tests/.swiftlint.yml`
- `swift-format`: `.swift-format`
- `typescript`: `tsconfig.shared.json`
- `eslint`: `eslint.shared.js`
- `browser-extension`: `eslint.extension.js`, `vitest.extension.js`, `vitest.extension.d.ts`, `svelte.config.js`, `.prettierrc.json`, and `fake-browser.setup.ts` and `testing-library.setup.ts` in `tests/setup/`

#### Scenario: Unit of several files
- **WHEN** a component has `eslint.extension.js`, `svelte.config.js` and `eslint.config.js`
- **THEN** the unit `tooling/browser-extension` is made of the first two

### Requirement: Shared Swift settings that are not used
When a component has `swiftlint` and its `.swiftlint.yml` lacks the line `parent_config: swiftlint.shared.yml`, `frip status` SHALL report an issue naming the file and the line. frip SHALL NOT change the file.

#### Scenario: Parent not named
- **WHEN** `luthor` has `swiftlint.shared.yml` and a `.swiftlint.yml` without `parent_config`
- **THEN** its `issues` name `.swiftlint.yml` and the line

### Requirement: Shared TypeScript settings that are not used
`frip status` SHALL report an issue, naming the file and what it lacks, when a component has a unit and its own file does not name the shared one. frip SHALL look for the text, and SHALL NOT interpret, run or change the file.

- `typescript`: `tsconfig.json` names `./tsconfig.shared.json`
- `eslint`: `eslint.config.js` names `./eslint.shared.js`
- `browser-extension`: `eslint.config.js` names `./eslint.extension.js`, and `vitest.config.ts` names `./vitest.extension.js`

#### Scenario: One of two files
- **WHEN** a component's `eslint.config.js` imports `./eslint.extension.js`, and its `vitest.config.ts` does not import `./vitest.extension.js`
- **THEN** the issue names `vitest.config.ts` only

#### Scenario: Own settings beside the shared ones
- **WHEN** `tsconfig.json` extends `./.wxt/tsconfig.json` and `./tsconfig.shared.json`, and sets an option of its own
- **THEN** no issue is reported about it

### Requirement: Swift and TypeScript starters
When `frip setup tooling` adds one of these units to a component that lacks the unit's own file, it SHALL add a first version of that file which uses every tooling unit the component then has. It SHALL leave a file that is there as it is, print what to add and, with `--pr`, put that in the pull request's text and leave the pull request open.

#### Scenario: New Swift project
- **WHEN** a Swift component has no SwiftLint settings and the user runs `frip setup tooling`
- **THEN** the new branch has the unit's files, and a `.swiftlint.yml` with `parent_config: swiftlint.shared.yml`

#### Scenario: New web page
- **WHEN** a component in TypeScript that is no browser extension has no `eslint.config.js`
- **THEN** the first `eslint.config.js` imports `./eslint.shared.js` and not `./eslint.extension.js`

#### Scenario: New extension
- **WHEN** a browser extension has neither `eslint.config.js` nor `vitest.config.ts`
- **THEN** the first `eslint.config.js` imports both shared files, with what turns off Prettier's rules last, and the first `vitest.config.ts` imports `./vitest.extension.js`

#### Scenario: Own settings there
- **WHEN** `anklipper` has an `eslint.config.js` that does not import the shared file, and the user runs `frip setup tooling --pr`
- **THEN** its `eslint.config.js` is unchanged, and the pull request's text has the import to add

### Requirement: Packages the shared settings import
When `frip setup tooling` adds `eslint` or `browser-extension`, it SHALL list the packages that the unit's files need and the component's `package.json` does not name, and say when `package.json` lacks `"type": "module"`. `frip status` SHALL report the same as an issue of a component that has the unit. frip SHALL NOT change `package.json` or install anything.

#### Scenario: Package missing
- **WHEN** `package.json` does not name `eslint-config-prettier`, and the user runs `frip setup tooling eslint --pr`
- **THEN** the pull request's text says to install `eslint-config-prettier`, and it stays open

#### Scenario: All there
- **WHEN** `package.json` names every package and has `"type": "module"`
- **THEN** nothing is said about packages

### Requirement: Starters for tests and types
When `frip setup tooling` adds `tooling/ruff` to a component, it SHALL also add those of `pytest.toml`, `.coveragerc.toml` and `ty.toml` whose tool has no settings in the component. It SHALL NOT record them, and neither `frip status` nor `frip update` SHALL mention or change them.

#### Scenario: New project
- **WHEN** a Python component has no settings for pytest, coverage or ty, and the user runs `frip setup tooling`
- **THEN** the new branch has all three files, and `.fripouille.yml` records only `tooling/ruff`

#### Scenario: Settings in pyproject.toml
- **WHEN** `music-tools` has `[tool.pytest.ini_options]` and `[tool.coverage.run]` in `pyproject.toml`, and nothing about ty
- **THEN** the branch has a `ty.toml`, and neither of the other two

#### Scenario: Settings in another file
- **WHEN** `yarkie`'s component `tools` has a `.coveragerc`
- **THEN** the branch has no `.coveragerc.toml`

#### Scenario: Deleted later
- **WHEN** a component has `tooling/ruff`, its `ty.toml` was deleted, and the user runs `frip setup tooling`
- **THEN** no `ty.toml` is added

### Requirement: Where the tools keep their settings
A tool SHALL count as having settings in a component when one of these is in its folder:

- pytest: `pytest.toml`, `.pytest.toml`, `pytest.ini`, `.pytest.ini`, a `[tool.pytest` table in `pyproject.toml`, `[pytest]` in `tox.ini`, or `[tool:pytest]` in `setup.cfg`
- coverage: `.coveragerc`, `.coveragerc.toml`, a `[tool.coverage.` table in `pyproject.toml`, or `[coverage:` in `tox.ini` or `setup.cfg`
- ty: `ty.toml`, or a `[tool.ty` table in `pyproject.toml`

#### Scenario: New form of the table
- **WHEN** `pyproject.toml` has `[tool.pytest]` and no `[tool.pytest.ini_options]`
- **THEN** no `pytest.toml` is added

#### Scenario: Older file
- **WHEN** a component has `setup.cfg` with `[tool:pytest]`
- **THEN** no `pytest.toml` is added
