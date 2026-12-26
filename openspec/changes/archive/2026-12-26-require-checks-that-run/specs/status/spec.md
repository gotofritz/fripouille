## ADDED Requirements

### Requirement: Workflows main does not wait for
For each instance that has `github/settings`, `frip status` SHALL ask GitHub which checks the default branch requires, and SHALL report the workflows that run on every pull request and none of whose jobs is among them. The summary SHALL have one issue that names them all, and the verbose report SHALL list them in the unit's `setup`, under `not_required`. When GitHub cannot be asked, the setup SHALL be `unchecked`.

#### Scenario: Nothing required
- **WHEN** `podcast-creator` has `ci.yml` and `quality-check.yml`, both for every pull request, and its `main` requires no checks
- **THEN** its `issues` has one entry that names both and says that a pull request can be merged before they pass

#### Scenario: One job stands for the others
- **WHEN** `ci.yml` has the jobs `Build & Test`, `Cross-compile` and `CI passed`, and `main` requires only `CI passed`
- **THEN** `ci.yml` is not reported

#### Scenario: Matrix
- **WHEN** the only job of `ci.yml` is `qa` with a matrix, and `main` requires `qa (3.14)`
- **THEN** `ci.yml` is not reported

#### Scenario: Unit not there
- **WHEN** an instance does not have `github/settings`
- **THEN** frip makes no request about it, and reports none of its workflows

### Requirement: Workflows that run on every pull request
A workflow SHALL count as running on every pull request when `pull_request` starts it with no filter on paths, no filter on branches that leaves out the default branch, and no list of `types` that leaves out new commits, and at least one of its jobs has no condition. The workflows of `github/audit-python`, `github/audit-go`, `github/audit-javascript` and `github/settings` SHALL never be reported.

#### Scenario: Filter on paths
- **WHEN** `luthor`'s `release.yml` runs only on pull requests that change some files
- **THEN** it is not reported, as a required check of it would wait for ever on the others

#### Scenario: Only for some pull requests
- **WHEN** the only job of `auto-merge.yml` has the condition `github.actor == 'dependabot[bot]'`
- **THEN** it is not reported

#### Scenario: Shared audit
- **WHEN** `miyagi` has `audit-python.yml` and `main` does not require `Python audit`
- **THEN** it is not reported

#### Scenario: Workflow that cannot be read
- **WHEN** `ci.yml` is not valid YAML
- **THEN** standard error has a warning that names it, and the rest of the report is as it would be without it

### Requirement: Workflows not required on purpose
An instance SHALL be able to list, under `not_required` in `.fripouille.yml`, the file names of workflows that its default branch does not wait for on purpose. `frip status` SHALL NOT report them. frip SHALL NOT write that key itself.

#### Scenario: The blog
- **WHEN** the blog's `.fripouille.yml` has `not_required: [hugo.yaml]` and its `main` requires no checks
- **THEN** it has no issue about `hugo.yaml`

## MODIFIED Requirements

### Requirement: Issues in the summary
In the summary, each instance SHALL have an `issues` list with one entry per problem, naming the strand and component: required targets it is missing, units it is missing, units whose version state is `behind`, `modified` or `unsynced`, with the synced and latest versions, a GitHub setup that does not work, and workflows that the default branch does not wait for. An instance with no problem SHALL have no `issues`.

#### Scenario: Issues
- **WHEN** component `worker/.` lacks `help`, `install` and `qa`, and its `mk/go.mk` is `unsynced` with latest version 1
- **THEN** `worker`'s `issues` has one entry naming the missing targets `help`, `install` and `qa` and one saying unit `go` is unsynced with latest 1

#### Scenario: Nothing wrong
- **WHEN** every component of `api` has its required targets and current includes
- **THEN** `api` has no `issues`
