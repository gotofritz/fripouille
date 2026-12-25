# Spec Delta

## ADDED Requirements

### Requirement: GitHub setup check
When the github strand is reported, `frip status` SHALL ask GitHub, for each instance that has `github/settings`, whether the variables and secrets the unit needs exist, and how the last run that applied the settings ended. That run is the newest one of the unit's workflow started by a push that succeeded or failed; others SHALL NOT count.

#### Scenario: Working
- **WHEN** `fripouille` has all four names and its last push run of `terraform.yml` succeeded
- **THEN** its setup is `working`, with no issue

#### Scenario: Plan on a pull request
- **WHEN** a pull request's run of `terraform.yml` succeeded and no push run exists
- **THEN** the setup is `never_applied`

#### Scenario: Unit not there
- **WHEN** instance `yarkie` does not have `github/settings`
- **THEN** frip makes no request about `yarkie`

### Requirement: Setup states
The verbose report SHALL give, for each instance checked, `setup` under its github strand: a `state`, the `missing_variables` and `missing_secrets` by name, and the last run's result, date and link. The state SHALL be `incomplete` (a name is missing), else `failing` (the last run failed), `never_applied` (no run), or `working`; and `unchecked` when GitHub could not be asked. In the summary every state but `working` and `unchecked` SHALL be an issue.

#### Scenario: Secrets missing
- **WHEN** `griot` has the unit and both variables, and neither secret
- **THEN** its `issues` has one entry naming `TF_API_TOKEN` and `TF_GITHUB_TOKEN`

#### Scenario: Token expired
- **WHEN** `luthor` has all four names and its last push run failed
- **THEN** its `issues` has one entry with that run's date and link

#### Scenario: Missing name after a success
- **WHEN** the last push run succeeded and `TF_WORKSPACE` has since been deleted
- **THEN** the state is `incomplete`

### Requirement: Setup that cannot be checked
When GitHub cannot be asked about an instance, `frip status` SHALL report everything else, mark that setup `unchecked`, warn on standard error, and exit as it would have otherwise. When the cause is that `gh` is missing, signed out or offline, one warning SHALL cover every instance.

#### Scenario: No network
- **WHEN** three instances have the unit and the machine is offline
- **THEN** the report is complete, the three are `unchecked`, standard error has one warning, and the exit status is zero

#### Scenario: No access to one repository
- **WHEN** GitHub refuses the request about `a` and answers for `b`
- **THEN** a warning names `a`, and `b`'s setup is reported

#### Scenario: No GitHub remote
- **WHEN** an instance has the unit and no GitHub `origin`
- **THEN** its setup is `unchecked`, with a warning naming it

## MODIFIED Requirements

### Requirement: Read-only status
`frip status` SHALL NOT create, modify or delete any file, under the root or in the hub, or anything on GitHub, and SHALL NOT execute any file found in a project. The only external programs it runs are `git`, with read-only subcommands, and, for the GitHub setup check only, `gh`, with read-only requests. It SHALL make no other network request, and SHALL NOT read or keep a token.

#### Scenario: Tree unchanged
- **WHEN** the user runs `frip status`
- **THEN** every file and git ref under the root, and the hub, are unchanged

#### Scenario: Another strand only
- **WHEN** the user runs `frip status --make`
- **THEN** frip does not run `gh`

### Requirement: No file content in the report
The report and all messages SHALL identify files only by path, last commit date and fingerprint, and SHALL NOT include any file content, nor the value of any Actions variable.

#### Scenario: Secret in a Makefile
- **WHEN** an instance's `Makefile` contains `TOKEN := abc123`
- **THEN** `abc123` does not appear in the report or on standard error

#### Scenario: Variable value
- **WHEN** GitHub answers that `TF_WORKSPACE` has the value `my-workspace`
- **THEN** `my-workspace` does not appear in the report or on standard error

### Requirement: Status output format
`frip status` SHALL write the report to standard output as YAML by default or JSON with `--format json`, with `root`, `status_at`, `strands`, `by_instance`, `new`, `missing` and `by_strand`. Without `--verbose` it SHALL write the summary report; with `--verbose`, the verbose report, whose `by_instance` gives each instance's `path`, `github`, `components` and `strands`. The same files and the same state on GitHub SHALL give byte-identical reports apart from `status_at`.

#### Scenario: Stable status
- **WHEN** the user runs `frip status` twice on an unchanged tree, with nothing changed on GitHub
- **THEN** the two reports are identical except for `status_at`

### Requirement: Issues in the summary
In the summary, each instance SHALL have an `issues` list with one entry per problem, naming the strand and component: required targets it is missing, units it is missing, units whose version state is `behind`, `modified` or `unsynced`, with the synced and latest versions, and a GitHub setup that does not work. An instance with no problem SHALL have no `issues`.

#### Scenario: Issues
- **WHEN** component `worker/.` lacks `help`, `install` and `qa`, and its `mk/go.mk` is `unsynced` with latest version 1
- **THEN** `worker`'s `issues` has one entry naming the missing targets `help`, `install` and `qa` and one saying unit `go` is unsynced with latest 1

#### Scenario: Nothing wrong
- **WHEN** every component of `api` has its required targets and current includes
- **THEN** `api` has no `issues`
