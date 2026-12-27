# status Specification

## Purpose

`frip status` shows, read-only, how the repositories frip knows compare:
for each instance and strand, which files it has and whether they match
the same files elsewhere, so drift is visible before anything is synced.

## Requirements

### Requirement: Status scope
`frip status` SHALL look only at instances: projects under the root (found as `frip discover` finds them) that have a `.fripouille.yml`. Run inside an instance, it SHALL look at that instance only.

#### Scenario: New repositories are left out
- **WHEN** the root holds `a` with `.fripouille.yml` and `b` without
- **THEN** the status report lists `a` and not `b`

#### Scenario: Inside an instance
- **WHEN** the user runs `frip status` inside instance `a`
- **THEN** the status report lists `a` only

### Requirement: Read-only status
Without `--pull`, `frip status` SHALL NOT create, modify or delete any file, under the root or in the hub, or any git ref, or anything on GitHub. With or without it, frip SHALL NOT execute any file found in a project. The only external programs it runs are `git`, with read-only subcommands except to pull, and `gh`, with read-only requests. Without `--pull` it SHALL make no other network request. It SHALL NOT read or keep a token.

#### Scenario: Tree unchanged
- **WHEN** the user runs `frip status`
- **THEN** every file and git ref under the root, and the hub, are unchanged

#### Scenario: Another strand only
- **WHEN** the user runs `frip status --make`
- **THEN** frip asks GitHub about each copy's default branch only, and nothing about variables, secrets, runs or required checks

#### Scenario: Copy behind GitHub
- **WHEN** the user runs `frip status` and `yarkie`'s copy is behind GitHub
- **THEN** nothing is fetched, and `yarkie`'s `origin/main` stays where it was

### Requirement: Strand selection
Strand flags SHALL limit the report to the strands named. With no strand flag, frip SHALL report every strand it has. The report SHALL list the strands reported, in name order, under `strands`.

#### Scenario: No strand flag
- **WHEN** the user runs `frip status` and frip has the strands `make` and `terraform`
- **THEN** the report's `strands` is `[make, terraform]`

#### Scenario: One strand flag
- **WHEN** the user runs `frip status --make` and frip has the strands `make` and `terraform`
- **THEN** the report's `strands` is `[make]` and no `terraform` data appears in it

### Requirement: Instance components
For each instance, the report SHALL list its components, keyed by path relative to the instance (`.` for the root), each with its sorted `languages` and its `function` (the declared function when there is one, as `frip discover` reports it), whether or not any strand has files in it.

#### Scenario: Components without strand files
- **WHEN** instance `yarkie` has components `tools` (python) and `ui` (typescript spa) and no Makefile
- **THEN** under `yarkie`, `components` lists `tools` and `ui` with their languages and functions, and its `make` strand is empty

### Requirement: Strand files by component
In the verbose report, for each instance and reported strand, frip SHALL list the strand's files grouped by component: each file belongs to the nearest component folder above it, or to `.` when there is none, and is keyed by its path relative to that component. Each file SHALL have the date of the last commit that changed it and a content fingerprint. A strand with no files SHALL be reported as empty.

#### Scenario: Committed file
- **WHEN** instance `api`'s root `Makefile` was last changed in a commit dated 2026-11-28
- **THEN** under `api`'s `make` strand, component `.`, `Makefile` has `last_commit: 2026-11-28` and a fingerprint

#### Scenario: File in a component
- **WHEN** instance `nutrisho` has `extension/Makefile` and `extension` is a component
- **THEN** it is listed under component `extension` as `Makefile`

#### Scenario: Untracked file
- **WHEN** a strand file exists but has never been committed
- **THEN** it is listed with an empty `last_commit`

#### Scenario: Strand absent
- **WHEN** an instance has no Makefile
- **THEN** its `make` strand is empty

#### Scenario: No git
- **WHEN** `git` is not available and an instance has a `Makefile`
- **THEN** `Makefile` is listed with its fingerprint and an empty `last_commit`

### Requirement: Files outside strand scope
Strand files SHALL be taken from the same file list as component search: the files git reports (tracked, plus untracked and not ignored), or the fallback walk when there is no git. Files in nested repositories, hidden folders other than those a strand names, and folders matched by the hub's `ignored` list SHALL NOT be listed.

#### Scenario: Gitignored dependency folder
- **WHEN** an instance's `.gitignore` lists `node_modules/` and it contains `node_modules/pkg/Makefile`
- **THEN** that file is not listed under the `make` strand

#### Scenario: Nested repository
- **WHEN** an instance contains `third_party/lib/.git` and `third_party/lib/Makefile`
- **THEN** `third_party/lib/Makefile` is not listed

### Requirement: Content fingerprint
A file's fingerprint SHALL depend only on its content, with CRLF and LF line endings treated as equal. Files with the same content SHALL have the same fingerprint, and files with different content SHALL have different fingerprints.

#### Scenario: Same Makefile in two repositories
- **WHEN** instances `api` and `worker` have byte-identical `Makefile`s
- **THEN** both files have the same fingerprint

#### Scenario: Line endings only
- **WHEN** two files differ only in CRLF versus LF line endings
- **THEN** they have the same fingerprint

### Requirement: Report by strand
The verbose report SHALL have a `by_strand` section with, for each reported strand and each group of components with the same languages and function (`<languages>/<function>`), every file path (relative to its component) grouped into variants by fingerprint, each variant listing its `instance/component` names and its latest commit date, plus the instances without the strand.

#### Scenario: Like compared with like
- **WHEN** `wxt.mk` is identical in anklipper's `.` and nutrisho's `extension` (both browser-extension) but different in `yarkie/ui` (spa)
- **THEN** in the verbose report, under `by_strand.make` group `typescript/browser-extension`, path `wxt.mk` has one variant listing `anklipper/.` and `nutrisho/extension`, and `yarkie/ui` appears only under group `typescript/spa`

#### Scenario: Diverging copies
- **WHEN** root `Makefile` is identical in go cli instances `api` and `worker` but different in go cli instance `web`
- **THEN** in the verbose report, under `by_strand.make` group `go/cli`, path `Makefile` has two variants: one with `api/.` and `worker/.`, one with `web/.`

#### Scenario: Instances without the strand
- **WHEN** only `api` of instances `api` and `docs` has a Makefile
- **THEN** the verbose report's `by_strand.make` lists `docs` among instances without the strand

### Requirement: No file content in the report
The report and all messages SHALL identify files only by path, last commit date and fingerprint, and SHALL NOT include any file content, nor the value of any Actions variable.

#### Scenario: Secret in a Makefile
- **WHEN** an instance's `Makefile` contains `TOKEN := abc123`
- **THEN** `abc123` does not appear in the report or on standard error

#### Scenario: Variable value
- **WHEN** GitHub answers that `TF_WORKSPACE` has the value `my-workspace`
- **THEN** `my-workspace` does not appear in the report or on standard error

### Requirement: Status output format
`frip status` SHALL write the report to standard output as YAML by default or JSON with `--format json`, with `root`, `status_at`, `strands`, `by_instance`, `new`, `missing` and `by_strand`. Without `--verbose` it SHALL write the summary report; with `--verbose`, the verbose report, whose `by_instance` gives each instance's `path`, `github`, `copy`, `components` and `strands`. The same files and the same state on GitHub SHALL give byte-identical reports apart from `status_at`.

#### Scenario: Stable status
- **WHEN** the user runs `frip status` twice on an unchanged tree, with nothing changed on GitHub
- **THEN** the two reports are identical except for `status_at`

### Requirement: Unit versions in status
For each unit of each component, `frip status` SHALL report, under `units` by the unit's name, its unit key, its fingerprint and a `version` state, with the synced and latest version numbers that apply: `current` (unchanged, latest), `behind` (unchanged, older), `modified` (changed since its synced version), `unsynced` (has versions, no `synced` entry) or `untracked` (no versions). Targets SHALL have neither.

#### Scenario: Behind
- **WHEN** component `api/.` is synced to version 3 of `make/go`, its include and helper files still match version 3, and the latest version is 4
- **THEN** status reports `go` as `behind` with synced 3 and latest 4

#### Scenario: Modified locally
- **WHEN** component `api/.` is synced to version 4 and `mk/go/check-coverage.sh` has since changed
- **THEN** status reports `go` as `modified` with synced 4

#### Scenario: Not a unit yet
- **WHEN** a component has `mk/python.mk` and the hub has no versions of `make/python`
- **THEN** status reports `python` as `untracked`

#### Scenario: Unit of the whole repository
- **WHEN** instance `a` is synced to version 1 of `github/settings`, the latest, and has since edited `.github/workflows/terraform.yml`
- **THEN** status reports `settings` as `modified` with synced 1, under `a`'s component `.`

### Requirement: Missing shared includes
In the verbose report, for each instance that has files in the make strand, `frip status` SHALL list under `missing_units`, by component path, the shared includes that component should have and does not: `common` for a component holding a `Makefile`, and for each of a component's languages the include of that name. An include SHALL be expected only when the hub has a version of it, and SHALL count as present when the component or a component folder above it, up to the instance's root, holds it.

#### Scenario: Go project without the include
- **WHEN** the hub has versions of `make/go` and go component `podcast-creator/.` has a `Makefile` and no `mk/go.mk`
- **THEN** status lists `go` as a missing include of `podcast-creator`'s component `.`

#### Scenario: Nobody has written it
- **WHEN** `luthor` has the terraform component `infra` and the hub has no versions of `make/terraform`
- **THEN** no missing include is listed for `infra`

#### Scenario: Include at the root
- **WHEN** the hub has versions of `make/python`, and `nutrisho` has the python component `server` and `mk/python.mk` at its root
- **THEN** `python` is not listed as missing for `server`

#### Scenario: Include not needed
- **WHEN** the hub has versions of `make/go`, go component `tools` has a `Makefile` and no `mk/go.mk`, and `.fripouille.yml` has `not_needed: { tools: [make/go] }`
- **THEN** `go` is not listed as missing for `tools`, and is listed under `not_needed` for it

### Requirement: Summary report
Without `--verbose`, `frip status` SHALL write a summary: for each instance, its `path`, `github`, and `components`, each with its sorted `languages`, its `function` and the sorted names of the strands it has files in, and no file, target, date or fingerprint. The summary's `by_strand` SHALL give, for each reported strand, every file path and target name, each with the sorted `instance/component` names it is in, without dates, fingerprints, variants or language and function groups.

#### Scenario: Default report
- **WHEN** go cli instances `api` and `worker` both have a root `Makefile`, with different content, and the user runs `frip status`
- **THEN** `by_instance.api.components["."]` has `languages: [go]`, `function: cli` and `strands: [make]`, and `by_strand.make.files.Makefile` is `[api/., worker/.]`, with no fingerprint or date anywhere in the report

#### Scenario: Keys scripts rely on
- **WHEN** the user runs `frip status | yq '.by_instance | keys'`
- **THEN** it lists the instances' names, as with `--verbose`

### Requirement: Issues in the summary
In the summary, each instance SHALL have an `issues` list with one entry per problem. The first SHALL be that its copy is behind GitHub, when it is. The others name the strand and component: required targets it is missing, units it is missing, units whose version state is `behind`, `modified` or `unsynced`, with the synced and latest versions, a GitHub setup that does not work, and workflows that the default branch does not wait for. An instance with no problem SHALL have no `issues`.

#### Scenario: Issues
- **WHEN** component `worker/.` lacks `help`, `install` and `qa`, and its `mk/go.mk` is `unsynced` with latest version 1
- **THEN** `worker`'s `issues` has one entry naming the missing targets `help`, `install` and `qa` and one saying unit `go` is unsynced with latest 1

#### Scenario: Nothing wrong
- **WHEN** every component of `api` has its required targets and current includes
- **THEN** `api` has no `issues`

### Requirement: New and missing repositories
Both reports SHALL list under `new`, by name with their path, the projects under the root that have no `.fripouille.yml`, and under `missing`, by name with their path, the hub's instances under the root whose folder does not exist. Run inside an instance, both SHALL be empty.

#### Scenario: New repositories listed
- **WHEN** the root holds `a` with `.fripouille.yml` and `b` without
- **THEN** `b` is listed under `new` with its path, and not under `by_instance`

#### Scenario: Instance folder gone
- **WHEN** the hub has instance `old` at `~/work/old`, under the root, and that folder was deleted
- **THEN** `old` is listed under `missing` with its path

### Requirement: Verbose report
`frip status --verbose` SHALL write the verbose report: everything the summary omits, plus `new` and `missing`. Strand files by component, Unit versions in status, Missing shared includes and Report by strand describe what it holds; in the summary, those findings appear only as issues.

#### Scenario: Verbose report
- **WHEN** the user runs `frip status --verbose`
- **THEN** `by_instance` gives each instance's per-component files with `last_commit` and `fingerprint`, and `by_strand` groups files into fingerprint variants by `<languages>/<function>`

### Requirement: Units not needed in status
The verbose report SHALL list under `not_needed`, by strand and component path, the units an instance declares as not needed and does not have, and SHALL NOT list them under `missing_units`. The summary SHALL NOT raise an issue for them.

#### Scenario: Missing and not needed told apart
- **WHEN** the hub has a version of `github/settings`, neither `yarkie` nor `events-calendar` has the unit, and only `events-calendar` declares it as not needed
- **THEN** the summary has an issue for `yarkie` only, and the verbose report lists `settings` under `missing_units` for `yarkie` and under `not_needed` for `events-calendar`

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
The verbose report SHALL give, for each instance checked, `setup` in the unit's entry: a `state`, the `missing_variables` and `missing_secrets` by name, and the last run's result, date and link. The state SHALL be `incomplete` (a name is missing), else `failing` (the last run failed), `never_applied` (no run), or `working`; and `unchecked` when GitHub could not be asked. In the summary every state but `working` and `unchecked` SHALL be an issue.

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
When GitHub cannot be asked about an instance, `frip status` SHALL report everything else, mark that setup `unchecked`, warn on standard error, and exit as it would have otherwise. When the cause is that `gh` is missing, signed out or offline, one warning SHALL cover every instance, and the copies that could not be checked.

#### Scenario: No network
- **WHEN** three instances have the unit and the machine is offline
- **THEN** the report is complete, the three are `unchecked`, standard error has one warning, and the exit status is zero

#### Scenario: No access to one repository
- **WHEN** GitHub refuses the request about `a` and answers for `b`
- **THEN** a warning names `a`, and `b`'s setup is reported

#### Scenario: No GitHub remote
- **WHEN** an instance has the unit and no GitHub `origin`
- **THEN** its setup is `unchecked`, with a warning naming it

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

### Requirement: Copies behind GitHub
For each instance with a GitHub `origin`, whichever strands are reported, `frip status` SHALL ask GitHub for the latest commit of the default branch. The copy is `behind` when the commit it has checked out does not include that one, and `current` otherwise. The summary SHALL have an issue for a copy that is behind, naming the default branch, and the branch checked out when it is another. The verbose report SHALL give the state and both branches under `copy`.

#### Scenario: Merged on GitHub and not pulled
- **WHEN** a pull request was merged into `yarkie`'s `main` and the copy, on `main`, was not pulled
- **THEN** the first of `yarkie`'s `issues` is `behind GitHub: main has newer commits`

#### Scenario: Commits that are not pushed
- **WHEN** the copy has every commit of GitHub's `main` and one more
- **THEN** it is `current`, with no issue

#### Scenario: Another branch without the latest commit
- **WHEN** the copy is on `fix/typo`, which does not include the latest commit of `main`
- **THEN** the issue names both `main` and `fix/typo`

#### Scenario: Another branch with the latest commit
- **WHEN** the copy is on `fix/typo`, which includes the latest commit of `main`
- **THEN** it is `current`

### Requirement: Warning about copies behind GitHub
When at least one copy is behind, `frip status` SHALL write one warning to standard error with their number, saying that their issues may be solved on GitHub already. Without `--pull` it SHALL suggest `frip status --pull`. The exit status SHALL NOT change.

#### Scenario: Several copies
- **WHEN** 14 of 15 copies are behind and the user runs `frip status`
- **THEN** standard error has one warning that says 14 and suggests `frip status --pull`, and the exit status is zero

#### Scenario: All up to date
- **WHEN** no copy is behind
- **THEN** there is no such warning

### Requirement: Copies that cannot be checked
When GitHub cannot be asked about a copy, its state SHALL be `unchecked`, with a warning, no issue, and the same exit status. An instance with no GitHub `origin` SHALL have no `copy` state, and no warning about it.

#### Scenario: Offline
- **WHEN** the machine is offline and no instance has a unit that needs something on GitHub
- **THEN** the report is complete, every copy is `unchecked`, and standard error has one warning

#### Scenario: Never on GitHub
- **WHEN** `notes` has no `origin`
- **THEN** nothing is asked about it, and nothing is said about its copy

### Requirement: Pull before the report
`frip status --pull` SHALL first bring each copy that is behind up to GitHub's default branch, when that branch is checked out, and then report on the result. It SHALL only fast-forward, SHALL run no hook, and SHALL ask nothing. Standard error SHALL have one line for each copy pulled. It covers the same instances as the report: inside an instance, that one only. Projects without `.fripouille.yml` SHALL NOT be pulled.

#### Scenario: Old copies
- **WHEN** `yarkie` and `miyagi` are behind, on `main`, with nothing unsaved, and the user runs `frip status --pull`
- **THEN** both are at GitHub's `main`, standard error has a line for each, and the report has only the issues that remain there

#### Scenario: Nothing to pull
- **WHEN** every copy is current and the user runs `frip status --pull`
- **THEN** no copy changes, and the report is the same as without `--pull`

#### Scenario: Inside an instance
- **WHEN** the user runs `frip status --pull` inside `yarkie`, and `miyagi` is behind too
- **THEN** only `yarkie` is pulled

### Requirement: Copies that --pull leaves alone
`frip status --pull` SHALL NOT change a copy that is behind when it has unsaved changes (tracked files that are modified or staged), when its default branch has commits that GitHub does not, when another branch or no branch is checked out, or when pulling would overwrite an untracked file that is not ignored. For each it SHALL write a warning with the name and the reason, report the copy as it is, and go on with the others. The exit status SHALL NOT change.

#### Scenario: Unsaved changes
- **WHEN** `luthor` is behind and has a modified file
- **THEN** a warning says that `luthor` was not pulled because it has unsaved changes, no file or ref of it changes, and it is reported as behind

#### Scenario: Unsaved changes in a current copy
- **WHEN** `luthor` has a modified file and is not behind
- **THEN** there is no warning about it

#### Scenario: Another branch
- **WHEN** `griot` is behind, on `fix/typo`, with nothing unsaved
- **THEN** a warning names `fix/typo`, `griot` stays on it, and its `main` does not move

#### Scenario: Both have new commits
- **WHEN** `anklipper`'s `main` has a commit that was never pushed, and GitHub's has a newer one
- **THEN** a warning says so, and `main` stays where it was

#### Scenario: Ignored file in the way
- **WHEN** GitHub's `main` adds `.env.example`, and the copy has an ignored file of that name
- **THEN** the copy is pulled, and the file is the one from GitHub

#### Scenario: Untracked file in the way
- **WHEN** GitHub's `main` adds `todo.txt`, and the copy has an untracked file of that name
- **THEN** the file keeps its content, no other file changes, and a warning names it

#### Scenario: One fails
- **WHEN** GitHub refuses the fetch of `a`, and `b` is behind too
- **THEN** a warning names `a`, and `b` is pulled

### Requirement: Files that do not stop a pull
An untracked file that GitHub's branch does not have SHALL NOT stop `frip status --pull`. An ignored file SHALL NOT stop it either, and SHALL be replaced when GitHub's branch has one of the same name.

#### Scenario: Untracked file
- **WHEN** `griot` is behind, and has a `todo.txt` that git does not track and GitHub does not have
- **THEN** `griot` is pulled, and `todo.txt` is as it was

### Requirement: Required targets not needed in status
A required target that an instance declares as not needed for a component, and that the component does not have, SHALL NOT be reported as missing: not in the summary's `issues`, nor under `missing` for the component or its group. The verbose report SHALL list it under `not_needed`, by strand and component path, together with the units.

#### Scenario: Blog without tests
- **WHEN** component `.` of `blog` has `help`, `lint` and `qa` but no `test`, and its `.fripouille.yml` has `not_needed: { .: [make/test] }`
- **THEN** `blog` has no issue about targets, and the verbose report lists `test` under `not_needed` for component `.`

#### Scenario: Another target is missing
- **WHEN** component `.` of `blog` has neither `lint` nor `test`, and declares only `make/test` as not needed
- **THEN** the issue names `lint` only

#### Scenario: Another component
- **WHEN** components `.` and `tools` both lack `test`, and `make/test` is declared for `.` only
- **THEN** `test` is missing for `tools` and not for `.`
