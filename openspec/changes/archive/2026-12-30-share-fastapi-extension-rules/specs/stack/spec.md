# stack Delta

## MODIFIED Requirements

### Requirement: Known functions
The functions SHALL be `app`, `browser-extension`, `cli`, `django-app`, `fastapi-app`, `github-settings`, `library`, `rest-server`, `spa` and `unknown`. One that no rule detects MAY be declared.

#### Scenario: Django app declared as something else
- **WHEN** component `server` has `manage.py` and `.fripouille.yml` declares `server: { function: rest-server }`
- **THEN** its function is `rest-server`, its detected function is `django-app`, and there is no warning

#### Scenario: FastAPI app
- **WHEN** component `.` has only `pyproject.toml` and `uv.lock`, and `.fripouille.yml` declares `.: { function: fastapi-app }`
- **THEN** its function is `fastapi-app`, its detected function is `unknown`, and there is no warning
