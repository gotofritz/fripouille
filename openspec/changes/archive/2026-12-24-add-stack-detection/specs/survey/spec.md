# Spec Delta

## MODIFIED Requirements

### Requirement: Report by project
The report SHALL have `surveyed_at`, `root`, `skipped` and a `by_project` section keyed by project name, giving each project's path, git facts and `components`. Each component, keyed by its path, SHALL give `exists`, `languages`, `tools`, `function`, `function_detected`, `function_declared` (empty when not declared) and `evidence`.

#### Scenario: Project entry
- **WHEN** project `api` at `~/work/api` has `origin` `https://github.com/acme/api.git` on branch `main`
- **THEN** `by_project.api` has `path` `~/work/api` expanded to an absolute path, `github: acme/api`, `branch: main` and `head` set to the short head commit

#### Scenario: Components in the report
- **WHEN** project `yarkie` has `tools/pyproject.toml` with `tools/uv.lock`, and `ui/package.json` with `ui/tsconfig.json` and `ui/vite.config.ts`
- **THEN** `by_project.yarkie.components` has `tools` with languages `[python]`, tools `[uv]`, function `unknown`, and `ui` with languages `[typescript]`, function `spa`

#### Scenario: Project without components
- **WHEN** a project has no manifest
- **THEN** its `components` is an empty map
