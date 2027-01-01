# stack Specification

## Purpose

The stack capability tells which components a project is made of, and for
each one its languages, tools and tags, so later commands can compare
like with like across repositories.

## Requirements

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

### Requirement: Files considered
Component search SHALL consider the files git reports for the project: tracked files and untracked files that git does not ignore. Files in nested repositories, hidden folders, and folders matched by the hub's `ignored` list SHALL NOT be considered. A folder of `*.tf` files inside a Terraform component SHALL be part of that component, not a component of its own.

#### Scenario: Gitignored dependency folder
- **WHEN** a project's `.gitignore` lists `node_modules/`, and the project has `package.json` and `node_modules/left-pad/package.json`
- **THEN** its only component is `.`

#### Scenario: Untracked manifest
- **WHEN** a project has a new, uncommitted, not ignored `tools/pyproject.toml`
- **THEN** `tools` is a component

#### Scenario: Nested repository
- **WHEN** a project contains `third_party/lib/.git` and `third_party/lib/go.mod`
- **THEN** `third_party/lib` is not a component

#### Scenario: Terraform module
- **WHEN** a project has `infra/main.tf` and `infra/modules/repo/main.tf`
- **THEN** its only Terraform component is `infra`

#### Scenario: Ignored folder inside a project
- **WHEN** the hub's `ignored` has `~/work/a/experiments` and project `a` at `~/work/a` has `experiments/go.mod`
- **THEN** `experiments` is not a component of `a`

### Requirement: Files considered without git
When a project has no `.git`, or `git` is not available, component search SHALL walk the project's folders instead, without following symbolic links, skipping nested project roots, hidden folders, folders matched by the hub's `ignored` list, and these dependency or build folders: `node_modules`, `vendor`, `.venv`, `venv`, `.build`, `.terraform`, `dist`, `build`, `target`, `DerivedData`.

#### Scenario: Dependency folder without git
- **WHEN** a project without `.git` has `package.json` and `node_modules/left-pad/package.json`
- **THEN** its only component is `.`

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

### Requirement: Evidence
Each component SHALL list, as paths relative to the project root, the files and folders that gave its languages, tools and detected tags.

#### Scenario: Evidence for a Swift app
- **WHEN** component `App` holds `App/Luthor.xcodeproj`
- **THEN** its evidence includes `App/Luthor.xcodeproj`

### Requirement: Detected tags
Each component SHALL have the detected tags whose rule matches: `browser-extension` for `wxt.config.*` in the component folder; `django` for `manage.py` in the component folder; `app` for an `*.xcodeproj` or `*.xcworkspace` folder; `cli` for `main.go` in the component folder or `cmd/*/main.go`. A component may match several, or none.

#### Scenario: Browser extension with a preview app
- **WHEN** component `.` has `wxt.config.ts` and `preview/vite.config.ts`
- **THEN** its only detected tag is `browser-extension`

#### Scenario: Single page app
- **WHEN** component `ui` has `vite.config.ts` and no `wxt.config.*`
- **THEN** it has no detected tags

#### Scenario: Go command
- **WHEN** component `.` has `go.mod` and `cmd/frip/main.go`
- **THEN** its detected tags are `cli`

#### Scenario: Nothing tells
- **WHEN** component `tools` has only `pyproject.toml` and `uv.lock`
- **THEN** it has no detected tags

#### Scenario: Django app
- **WHEN** component `server` has `pyproject.toml` and `manage.py`
- **THEN** its detected tags are `django`

### Requirement: Declared tags
A project MAY have a `.fripouille.yml` at its root with a `components` map from component path to `{ tags: [<name>, ...] }`. A declared list SHALL be the component's tags in place of the detected ones, also when it is empty; the detected tags SHALL still be reported. For a component declared without `tags`, such as `infra: {}`, the detected tags apply. A declared component with no manifest SHALL be reported as a component that does not exist yet.

#### Scenario: Declaration wins
- **WHEN** component `.` has the detected tag `cli` and `.fripouille.yml` declares `.: { tags: [cli, htmx] }`
- **THEN** its tags are `cli` and `htmx`, its declared tags are the same, and its detected tags are `cli`

#### Scenario: Nothing declared
- **WHEN** component `server` has the detected tag `django` and `.fripouille.yml` declares `server: {}`
- **THEN** its tags are `django`

#### Scenario: Declared empty
- **WHEN** component `.` has the detected tag `cli` and `.fripouille.yml` declares `.: { tags: [] }`
- **THEN** it has no tags

#### Scenario: Intended component
- **WHEN** `.fripouille.yml` declares `server: { tags: [fastapi] }` and the project has no `server` folder with a manifest
- **THEN** component `server` is reported with the tag `fastapi` and `exists: false`

### Requirement: Problems in an instance file
An unreadable or invalid `.fripouille.yml`, an unknown key in it, or an unknown tag SHALL produce a warning on standard error naming the project and the problem. Discovery SHALL continue, using detection only for that project; when only a tag is unknown, the component's other declared tags SHALL still apply.

#### Scenario: Unknown tag
- **WHEN** `.fripouille.yml` declares `ui: { tags: [cli, htxm] }`
- **THEN** a warning names the project, `ui`, `htxm` and the known tags, the tags of `ui` are `cli`, and frip exits with status 0

#### Scenario: Broken YAML
- **WHEN** a project's `.fripouille.yml` is not valid YAML
- **THEN** a warning names the project's `.fripouille.yml`, its components come from detection only, and the other projects are discovered as usual

### Requirement: Known tags
The tags SHALL be `app`, `browser-extension`, `cli`, `django`, `fastapi`, `htmx` and `starlette`. frip SHALL know a tag only when a unit is for components that have it. One that no rule detects MAY be declared.

#### Scenario: Several things at once
- **WHEN** component `.` has only `pyproject.toml` and `uv.lock`, and `.fripouille.yml` declares `.: { tags: [cli, htmx] }`
- **THEN** its tags are `cli` and `htmx`, it has no detected tags, and there is no warning

#### Scenario: Tag without a unit
- **WHEN** a tag is added to frip's list and no unit is for it
- **THEN** frip's own tests fail

### Requirement: Functions declared before tags
frip SHALL read `function` in an instance file as tags: `cli`, `app` and `browser-extension` as the tag of that name, `django-app` as `django`, `fastapi-app` as `fastapi`, and any other name as a component declared without `tags`. It SHALL say once for each project, on standard error, that `tags` replaces `function`. Where a component has both, `tags` SHALL win.

#### Scenario: Not changed yet
- **WHEN** `crm-jobs` declares `.: { function: django-app }` and `infra: { function: unknown }`
- **THEN** the tags of `.` are `django`, those of `infra` are the detected ones, one line names `crm-jobs`, and its `synced` and `not_needed` entries apply as before
