# Spec Delta

## Purpose

The stack capability tells which components a project is made of, and for
each one its languages, tools and function, so later commands can compare
like with like across repositories.

## ADDED Requirements

### Requirement: Components
A component SHALL be a folder in a project that holds at least one manifest. The project root SHALL be a component when it holds a manifest. Components SHALL be found down to `max_depth` levels below the project root, and SHALL be named by their path relative to the project root, `.` for the root.

#### Scenario: Single component at the root
- **WHEN** a project has `go.mod` at its root and no other manifest
- **THEN** it has one component, `.`

#### Scenario: Several components
- **WHEN** a project has `extension/package.json`, `server/pyproject.toml` and `terraform/github/main.tf`, and `max_depth` is 2
- **THEN** its components are `extension`, `server` and `terraform/github`

#### Scenario: No manifest
- **WHEN** a project holds only a `README.md`
- **THEN** it has no components

### Requirement: Manifests
The manifests SHALL be `go.mod`, `package.json`, `pyproject.toml`, `setup.py`, `requirements.txt`, `Package.swift`, `Cargo.toml`, `lakefile.lean`, `lakefile.toml`, an `*.xcodeproj` or `*.xcworkspace` folder, and any `*.tf` file.

#### Scenario: Xcode project as manifest
- **WHEN** a project has `App/Luthor.xcodeproj` and nothing else in `App`
- **THEN** `App` is a component

### Requirement: Folders outside component search
Component search SHALL skip `.git`, hidden folders, symbolic links, nested project roots, folders matched by `ignore`, and dependency or build folders (`node_modules`, `vendor`, `.venv`, `venv`, `.build`, `.terraform`, `dist`, `build`, `target`, `DerivedData`). A folder of `*.tf` files inside a Terraform component SHALL be part of that component, not a component of its own.

#### Scenario: Dependency folder
- **WHEN** a project has `package.json` and `node_modules/left-pad/package.json`
- **THEN** its only component is `.`

#### Scenario: Terraform module
- **WHEN** a project has `infra/main.tf` and `infra/modules/repo/main.tf`
- **THEN** its only Terraform component is `infra`

### Requirement: Languages
Each component SHALL list its languages, in name order, from these markers: `go.mod` (go); `pyproject.toml`, `setup.py` or `requirements*.txt` (python); `tsconfig*.json` (typescript); `package.json` without `tsconfig*.json` (javascript); `Package.swift`, `*.xcodeproj` or `*.xcworkspace` (swift); `Cargo.toml` (rust); `lakefile.lean`, `lakefile.toml` or `lean-toolchain` (lean); `*.tf` (terraform).

#### Scenario: TypeScript component
- **WHEN** component `ui` has `package.json` and `tsconfig.json`
- **THEN** its languages are `[typescript]`

#### Scenario: Two languages in one folder
- **WHEN** component `.` has `pyproject.toml` and `package.json` and no `tsconfig*.json`
- **THEN** its languages are `[javascript, python]`

### Requirement: Tools
Each component SHALL list its tools, in name order, from these markers in the component folder: `uv.lock` (uv), `poetry.lock` (poetry), `package-lock.json` (npm), `pnpm-lock.yaml` (pnpm), `yarn.lock` (yarn), `bun.lock` or `bun.lockb` (bun), `Makefile`, `makefile` or `GNUmakefile` (make), `Dockerfile` (docker).

#### Scenario: Python with uv
- **WHEN** component `server` has `pyproject.toml` and `uv.lock`
- **THEN** its tools are `[uv]`

### Requirement: Detected function
Each component SHALL have a detected function, one of `cli`, `rest-server`, `spa`, `browser-extension`, `app`, `library`, `github-settings` or `unknown`, from these rules in order, first match winning: `wxt.config.*` in the component folder (browser-extension); `manage.py` (rest-server); an `*.xcodeproj` or `*.xcworkspace` folder (app); `vite.config.*` in the component folder (spa); `main.go` in the component folder or `cmd/*/main.go` (cli); otherwise `unknown`.

#### Scenario: Browser extension with a preview app
- **WHEN** component `.` has `wxt.config.ts` and `preview/vite.config.ts`
- **THEN** its detected function is `browser-extension`

#### Scenario: Single page app
- **WHEN** component `ui` has `vite.config.ts` and no `wxt.config.*`
- **THEN** its detected function is `spa`

#### Scenario: Go command
- **WHEN** component `.` has `go.mod` and `cmd/frip/main.go`
- **THEN** its detected function is `cli`

#### Scenario: Nothing tells
- **WHEN** component `tools` has only `pyproject.toml` and `uv.lock`
- **THEN** its detected function is `unknown`

### Requirement: Evidence
Each component SHALL list, as paths relative to the project root, the files and folders that gave its languages, tools and detected function.

#### Scenario: Evidence for a Swift app
- **WHEN** component `App` holds `App/Luthor.xcodeproj`
- **THEN** its evidence includes `App/Luthor.xcodeproj`

### Requirement: Declared function
A project MAY have a `.fripouille.yml` at its root with a `components` map from component path to `{ function: <name> }`. A declared function SHALL be the component's function in place of the detected one; the detected function SHALL still be reported. A declared component with no manifest SHALL be reported as a component that does not exist yet. A declared function of `unknown` SHALL mean "not decided" and SHALL NOT replace the detected one.

#### Scenario: Declaration wins
- **WHEN** component `tools` is detected as `unknown` and `.fripouille.yml` declares `tools: { function: cli }`
- **THEN** its function is `cli`, its declared function is `cli` and its detected function is `unknown`

#### Scenario: Undecided declaration
- **WHEN** component `ui` is detected as `spa` and `.fripouille.yml` declares `ui: { function: unknown }`
- **THEN** its function is `spa`

#### Scenario: Intended component
- **WHEN** `.fripouille.yml` declares `server: { function: rest-server }` and the project has no `server` folder with a manifest
- **THEN** component `server` is reported with function `rest-server` and `exists: false`

### Requirement: Invalid instance file
An unreadable or invalid `.fripouille.yml`, an unknown key in it, or an unknown function name SHALL produce a warning on standard error naming the project and the problem. The survey SHALL continue, using detection only for that project, or for that component when only its function name is unknown.

#### Scenario: Unknown function name
- **WHEN** `.fripouille.yml` declares `ui: { function: webapp }`
- **THEN** a warning names the project, `ui` and `webapp`, component `ui` uses its detected function, and frip exits with status 0

#### Scenario: Broken YAML
- **WHEN** a project's `.fripouille.yml` is not valid YAML
- **THEN** a warning names the project's `.fripouille.yml`, its components come from detection only, and the other projects are surveyed as usual
