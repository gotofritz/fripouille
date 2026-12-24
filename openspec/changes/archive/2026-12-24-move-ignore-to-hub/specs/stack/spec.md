# Spec Delta

## MODIFIED Requirements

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
