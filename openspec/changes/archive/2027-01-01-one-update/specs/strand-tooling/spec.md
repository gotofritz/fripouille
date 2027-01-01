## MODIFIED Requirements

### Requirement: Ruff starter
When `frip update tooling` adds `tooling/ruff` to a component that has no `.ruff.toml`, no `ruff.toml` and no `[tool.ruff]` table in `pyproject.toml`, it SHALL add a `.ruff.toml` that extends the shared file. Otherwise it SHALL leave those files as they are, print the line that is missing and, with `--pr`, put it in the pull request's text and leave the pull request open.

#### Scenario: No ruff settings
- **WHEN** a Python component has no ruff settings and the user runs `frip update tooling`
- **THEN** the new branch has `ruff.shared.toml`, and a `.ruff.toml` with `extend = "ruff.shared.toml"`

#### Scenario: Own .ruff.toml
- **WHEN** `crm-jobs` has a `.ruff.toml` that extends nothing and the user runs `frip update tooling --pr`
- **THEN** its `.ruff.toml` is unchanged, the pull request's text has the line to add, and it stays open

#### Scenario: Settings that a new file would hide
- **WHEN** `music-tools` has a `[tool.ruff]` table and no `.ruff.toml`, and the user runs `frip update tooling --pr`
- **THEN** no `.ruff.toml` is added, and the pull request's text says to move the table to a `.ruff.toml` with that line

### Requirement: Swift and TypeScript starters
When `frip update tooling` adds one of these units to a component that lacks the unit's own file, it SHALL add a first version of that file which uses every tooling unit the component then has. It SHALL leave a file that is there as it is, print what to add and, with `--pr`, put that in the pull request's text and leave the pull request open.

#### Scenario: New Swift project
- **WHEN** a Swift component has no SwiftLint settings and the user runs `frip update tooling`
- **THEN** the new branch has the unit's files, and a `.swiftlint.yml` with `parent_config: swiftlint.shared.yml`

#### Scenario: New web page
- **WHEN** a component in TypeScript that is no browser extension has no `eslint.config.js`
- **THEN** the first `eslint.config.js` imports `./eslint.shared.js` and not `./eslint.extension.js`

#### Scenario: New extension
- **WHEN** a browser extension has neither `eslint.config.js` nor `vitest.config.ts`
- **THEN** the first `eslint.config.js` imports both shared files, with what turns off Prettier's rules last, and the first `vitest.config.ts` imports `./vitest.extension.js`

#### Scenario: Own settings there
- **WHEN** `anklipper` has an `eslint.config.js` that does not import the shared file, and the user runs `frip update tooling --pr`
- **THEN** its `eslint.config.js` is unchanged, and the pull request's text has the import to add

### Requirement: Packages the shared settings import
When `frip update tooling` adds `eslint` or `browser-extension`, it SHALL list the packages that the unit's files need and the component's `package.json` does not name, and say when `package.json` lacks `"type": "module"`. `frip status` SHALL report the same as an issue of a component that has the unit. frip SHALL NOT change `package.json` or install anything.

#### Scenario: Package missing
- **WHEN** `package.json` does not name `eslint-config-prettier`, and the user runs `frip update tooling eslint --pr`
- **THEN** the pull request's text says to install `eslint-config-prettier`, and it stays open

#### Scenario: All there
- **WHEN** `package.json` names every package and has `"type": "module"`
- **THEN** nothing is said about packages

### Requirement: Starters for tests and types
When `frip update tooling` adds `tooling/ruff` to a component, it SHALL also add those of `pytest.toml`, `.coveragerc.toml` and `ty.toml` whose tool has no settings in the component. It SHALL NOT record them, and neither `frip status` nor `frip update` SHALL mention or change them.

#### Scenario: New project
- **WHEN** a Python component has no settings for pytest, coverage or ty, and the user runs `frip update tooling`
- **THEN** the new branch has all three files, and `.fripouille.yml` records only `tooling/ruff`

#### Scenario: Settings in pyproject.toml
- **WHEN** `music-tools` has `[tool.pytest.ini_options]` and `[tool.coverage.run]` in `pyproject.toml`, and nothing about ty
- **THEN** the branch has a `ty.toml`, and neither of the other two

#### Scenario: Settings in another file
- **WHEN** `yarkie`'s component `tools` has a `.coveragerc`
- **THEN** the branch has no `.coveragerc.toml`

#### Scenario: Deleted later
- **WHEN** a component has `tooling/ruff`, its `ty.toml` was deleted, and the user runs `frip update tooling`
- **THEN** no `ty.toml` is added

### Requirement: Broken markers
When a file has a marker without its other half, or two blocks with the same key, `frip status` SHALL report an issue naming the file and the marker, and `frip adopt` and `frip update` SHALL leave that file alone and say why.

#### Scenario: End deleted
- **WHEN** `a`'s `.gitignore` has `# frip:begin tooling/gitignore` and no end
- **THEN** its `issues` name `.gitignore` and the missing end, and `frip update` does not change the file

### Requirement: Putting a block in a file
When `frip update tooling` adds a block unit, it SHALL put the block at the top of `.gitignore`, and directly below the line `repos:` of `.pre-commit-config.yaml` with the indentation of the items there. Where the file does not exist it SHALL make one with the block. It SHALL change no line that is there. With `--pr`, the pull request SHALL stay open, and its text SHALL say to take out what the block repeats, naming the hooks that are in both.

#### Scenario: Own lines kept
- **WHEN** `podcast-creator` has a `.gitignore` with `output/` and no block, and the user runs `frip update tooling gitignore --pr`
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

### Requirement: Own Dependabot entries
When the file has an entry outside the block for an ecosystem and directory, the block SHALL NOT have one for them. A repository with `.github/dependabot.yaml` SHALL get no block. `frip update tooling` SHALL change no entry that is there and, with `--pr`, SHALL name in the pull request's text those that frip would write itself once they are deleted.

#### Scenario: Own entry kept
- **WHEN** `nutrisho` has an entry for `npm` in `/extension` with the prefix `chore(ext)`, and the user runs `frip update tooling`
- **THEN** that entry is unchanged, and the block has none for `npm` in `/extension`

#### Scenario: Everything there already
- **WHEN** the file has an entry of its own for everything the block would have
- **THEN** no block is added, and `frip status` does not list `dependabot` as missing

### Requirement: Dependabot block in status
`frip status` SHALL list `dependabot` as missing from a repository without the block that should have one and does not declare it under `not_needed`, whatever the store has, and as `behind` when the block is not what frip would write.

#### Scenario: New shared workflow
- **WHEN** `yarkie` receives another shared workflow in a way other than `frip update`
- **THEN** `frip status` lists `dependabot` as `behind` until `frip update` has run
