## ADDED Requirements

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

## REMOVED Requirements

### Requirement: Detected function
**Reason**: components have tags in place of one function.
**Migration**: see "Detected tags".

### Requirement: Declared function
**Reason**: components have tags in place of one function.
**Migration**: see "Declared tags".

### Requirement: Invalid instance file
**Reason**: components have tags in place of one function.
**Migration**: see "Problems in an instance file".

### Requirement: Known functions
**Reason**: components have tags in place of one function.
**Migration**: see "Known tags".

## MODIFIED Requirements

### Requirement: Evidence
Each component SHALL list, as paths relative to the project root, the files and folders that gave its languages, tools and detected tags.

#### Scenario: Evidence for a Swift app
- **WHEN** component `App` holds `App/Luthor.xcodeproj`
- **THEN** its evidence includes `App/Luthor.xcodeproj`
