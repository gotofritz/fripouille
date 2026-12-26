# Spec Delta

## ADDED Requirements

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
`frip status --pull` SHALL NOT change a copy that is behind when it has unsaved changes (modified, staged or untracked files that are not ignored), when its default branch has commits that GitHub does not, when another branch or no branch is checked out, or when pulling would overwrite an ignored file. For each it SHALL write a warning with the name and the reason, report the copy as it is, and go on with the others. The exit status SHALL NOT change.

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
- **THEN** the file keeps its content, and a warning says that the copy was not pulled

#### Scenario: One fails
- **WHEN** GitHub refuses the fetch of `a`, and `b` is behind too
- **THEN** a warning names `a`, and `b` is pulled

## MODIFIED Requirements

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

### Requirement: Status output format
`frip status` SHALL write the report to standard output as YAML by default or JSON with `--format json`, with `root`, `status_at`, `strands`, `by_instance`, `new`, `missing` and `by_strand`. Without `--verbose` it SHALL write the summary report; with `--verbose`, the verbose report, whose `by_instance` gives each instance's `path`, `github`, `copy`, `components` and `strands`. The same files and the same state on GitHub SHALL give byte-identical reports apart from `status_at`.

#### Scenario: Stable status
- **WHEN** the user runs `frip status` twice on an unchanged tree, with nothing changed on GitHub
- **THEN** the two reports are identical except for `status_at`

### Requirement: Issues in the summary
In the summary, each instance SHALL have an `issues` list with one entry per problem. The first SHALL be that its copy is behind GitHub, when it is. The others name the strand and component: required targets it is missing, units it is missing, units whose version state is `behind`, `modified` or `unsynced`, with the synced and latest versions, a GitHub setup that does not work, and workflows that the default branch does not wait for. An instance with no problem SHALL have no `issues`.

#### Scenario: Issues
- **WHEN** component `worker/.` lacks `help`, `install` and `qa`, and its `mk/go.mk` is `unsynced` with latest version 1
- **THEN** `worker`'s `issues` has one entry naming the missing targets `help`, `install` and `qa` and one saying unit `go` is unsynced with latest 1

#### Scenario: Nothing wrong
- **WHEN** every component of `api` has its required targets and current includes
- **THEN** `api` has no `issues`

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
