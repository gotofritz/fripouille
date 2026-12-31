# strand-tooling Delta

## MODIFIED Requirements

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

## ADDED Requirements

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
- **WHEN** `yarkie` receives another shared workflow
- **THEN** `frip status` lists `dependabot` as `behind` until `frip update` has run
