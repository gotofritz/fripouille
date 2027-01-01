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
The tooling strand SHALL include the files of every tooling unit, and the files of a repository's own that use them (`.ruff.toml`, `ruff.toml`, `.swiftlint.yml`, `tsconfig.json`, `eslint.config.js` and `vitest.config.ts`, the last two under any ending the tool reads), outside the folders `frip status` skips. Of the files that hold a block, `.gitignore` and `.pre-commit-config.yaml`, it SHALL include the one in the instance's top folder only. It SHALL include `.github/dependabot.yml` or `.yaml`.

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
The tooling units SHALL be `browser-extension`, `dependabot`, `eslint`, `gitignore`, `golangci-lint`, `pre-commit`, `ruff`, `swift-format`, `swiftlint` and `typescript`. `ruff` SHALL be made of the file `ruff.shared.toml` and `golangci-lint` of `.golangci.yml`; "Files of the Swift and TypeScript units" says what those are made of. Each SHALL be held by the component whose folder has its first file, unless it is a block: see "Units that are blocks" and "Dependabot block".

#### Scenario: Shared file and own file
- **WHEN** a component has `ruff.shared.toml` and `.ruff.toml`
- **THEN** the unit `tooling/ruff` is made of `ruff.shared.toml` only

#### Scenario: Not a unit
- **WHEN** the user runs `frip adopt tooling prettier`
- **THEN** frip exits with a non-zero status naming the ten units, and nothing changes

### Requirement: Missing tooling units
`frip status` SHALL list a tooling unit as missing from every component that should have it, when neither the component nor a component folder above it has it, the component does not declare it under `not_needed`, and the hub has a version of it. It does not matter whether the component has any file of the strand. "Who should have which tooling unit" says which units a component should have. Every instance should have `gitignore` and `pre-commit`, under component `.`.

#### Scenario: Settings in pyproject.toml only
- **WHEN** the hub has a version of `tooling/ruff`, and `music-tools` is in Python and has its ruff settings in `pyproject.toml`
- **THEN** `ruff` is listed as missing for `music-tools`

#### Scenario: Another language
- **WHEN** the hub has versions of every tooling unit, and `griot` is in Rust and has both blocks
- **THEN** no tooling unit is listed as missing for `griot`

#### Scenario: No code yet
- **WHEN** the hub has a version of `tooling/gitignore`, and an instance has no component in any language and no block
- **THEN** `gitignore` is listed as missing for its component `.`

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

### Requirement: Units that are blocks
The unit `gitignore` SHALL be made of a block in `.gitignore`, and `pre-commit` of one in `.pre-commit-config.yaml`. Both SHALL be held by component `.`, whatever components the instance has.

#### Scenario: File without a block
- **WHEN** an instance has a `.gitignore` with no markers
- **THEN** it does not have the unit `tooling/gitignore`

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

### Requirement: Dependabot block
The unit `dependabot` SHALL be a block in `.github/dependabot.yml` that frip works out from the repository, held by component `.`. It SHALL have no versions and SHALL NOT be recorded under `synced`. `frip adopt` SHALL refuse it and say why. When nothing is left for the block and the file has no other entry, the block SHALL hold an empty list, so that the file stays valid.

#### Scenario: Adopting it
- **WHEN** the user runs `frip adopt tooling dependabot`
- **THEN** frip exits with a non-zero status, says that it works the block out itself, and nothing changes

### Requirement: Entries of the Dependabot block
The block SHALL have, sorted, an entry for each of these:

- `gomod`, `uv`, `npm`, `swift` or `cargo`, for each component whose folder has `go.mod`, `uv.lock`, `package.json`, `Package.swift` or `Cargo.toml`
- `github-actions`, when there is a workflow, and `pre-commit`, when `.pre-commit-config.yaml` takes hooks from a repository
- `terraform` for `infra`, only where `github/settings` started

Each SHALL run weekly and put minor and patch versions in one pull request.

#### Scenario: Components in folders
- **WHEN** `yarkie` has a component `tools` with `uv.lock`
- **THEN** its block has an entry for `uv` with the directory `/tools`

### Requirement: Shared files in the Dependabot block
A unit SHALL count as started in the repository that its version 1 came from. In every other repository, the block SHALL leave out the workflows of a unit under `synced` with `exclude-paths`, and the hooks in the block of `tooling/pre-commit` with `ignore`. An entry that this leaves with nothing to update SHALL NOT be in the block.

#### Scenario: Received workflow
- **WHEN** `yarkie` has `github/audit-python`, whose version 1 came from `miyagi`
- **THEN** the `github-actions` entry of `yarkie` excludes `.github/workflows/audit-python.yml`, and that of `miyagi` does not

#### Scenario: Only shared workflows
- **WHEN** every workflow of `griot` came from other repositories
- **THEN** its block has no entry for `github-actions`

#### Scenario: Only shared hooks
- **WHEN** `griot`'s `.pre-commit-config.yaml` has no hook outside the block
- **THEN** its block has no entry for `pre-commit`

### Requirement: Own Dependabot entries
When the file has an entry outside the block for an ecosystem and directory, the block SHALL NOT have one for them. A repository with `.github/dependabot.yaml` SHALL get no block. `frip setup tooling` SHALL change no entry that is there and, with `--pr`, SHALL name in the pull request's text those that frip would write itself once they are deleted.

#### Scenario: Own entry kept
- **WHEN** `nutrisho` has an entry for `npm` in `/extension` with the prefix `chore(ext)`, and the user runs `frip setup tooling`
- **THEN** that entry is unchanged, and the block has none for `npm` in `/extension`

#### Scenario: Everything there already
- **WHEN** the file has an entry of its own for everything the block would have
- **THEN** no block is added, and `frip status` does not list `dependabot` as missing

### Requirement: Dependabot block in status
`frip status` SHALL list `dependabot` as missing from a repository without the block that should have one and does not declare it under `not_needed`, whatever the store has, and as `behind` when the block is not what frip would write.

#### Scenario: New shared workflow
- **WHEN** `yarkie` receives another shared workflow in a way other than `frip setup` or `frip update`
- **THEN** `frip status` lists `dependabot` as `behind` until `frip update` has run
