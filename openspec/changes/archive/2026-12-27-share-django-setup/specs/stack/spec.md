## ADDED Requirements

### Requirement: Known functions
The functions SHALL be `app`, `browser-extension`, `cli`, `django-app`, `github-settings`, `library`, `rest-server`, `spa` and `unknown`. One that no rule detects MAY be declared.

#### Scenario: Django app declared as something else
- **WHEN** component `server` has `manage.py` and `.fripouille.yml` declares `server: { function: rest-server }`
- **THEN** its function is `rest-server`, its detected function is `django-app`, and there is no warning

## MODIFIED Requirements

### Requirement: Detected function
Each component SHALL have a detected function, from these rules in order, first match winning: `wxt.config.*` in the component folder (browser-extension); `manage.py` in the component folder (django-app); an `*.xcodeproj` or `*.xcworkspace` folder (app); `vite.config.*` in the component folder (spa); `main.go` in the component folder or `cmd/*/main.go` (cli); otherwise `unknown`.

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

#### Scenario: Django app
- **WHEN** component `server` has `pyproject.toml` and `manage.py`
- **THEN** its detected function is `django-app`
