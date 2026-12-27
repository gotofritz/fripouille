# Design

## Context

`status` reads files and git only, and its spec forbids network requests. The
settings unit is the first one that can be right on disk and still not work.

What GitHub can tell, for a repository the user administers:

| Question | Where | Limit |
| --- | --- | --- |
| Do the variables exist? | `actions/variables` | |
| Do the secrets exist? | `actions/secrets` | names only, never values |
| Do they work? | the workflow's last push run | true at the time of that run |

## Goals / Non-Goals

**Goals:**

- One command answers "what needs attention", setup included.
- A failed check never hides or delays the rest of the report for long.

**Non-Goals:**

- Creating or repairing the setup (#42).
- Asking HCP Terraform anything.
- Variables and secrets set on an organization or an environment: the unit's
  README puts them on the repository.

## Decisions

### In `status`, without a flag

`discover` and `status` already are two commands for finding things out, and a
third would be one to forget. The check runs when the github strand is
reported and the instance has the unit, so `--make` is the way to stay offline.

*Alternative:* `adopt` or `update`. Rejected: they run when files change, while
this breaks at other times, such as when a token expires. They would also check
only the repositories being changed.

*Alternative:* an `--offline` flag. Left out: with no network the check gives up
by itself, and `--make` skips it.

### The last push run stands for HCP and the tokens

The workflow applies on a push to the default branch, and only then. A run that
succeeded had a workspace it could reach and tokens that worked, so frip needs
no HCP credential. Pull request runs only plan, and are not counted. Neither are
cancelled and skipped runs.

A token that expired after the last run is not seen until the next one. The
verbose report gives the run's date, so an old success shows as old.

### Names and runs are both read

A failed run does not say which name is missing, and a passed one may predate a
deleted secret. Three requests per repository answer both.

| Setup | `state` | Issue |
| --- | --- | --- |
| a variable or secret is missing | `incomplete` | the missing names |
| all there, last run failed | `failing` | date and link of the run |
| all there, no run | `never_applied` | says so |
| all there, last run passed | `working` | none |
| GitHub could not be asked | `unchecked` | none, a warning instead |

`incomplete` wins over a failed run, since it is the likely cause. The verbose
report still has the run.

### Through `gh`

`gh` is already signed in and handles its own token. Only github.com is asked,
the one host frip knows repositories on. A new leaf package, `internal/ghx`, runs
it as `gitx` runs git: no shell, a timeout, no prompts, and only `GET` requests to
fixed paths.

*Alternative:* Go's HTTP client with `gh auth token`. Rejected: frip would hold a
token.

Repositories are asked at the same time, each request with a time limit of 10
seconds. When `gh` is missing, signed out or offline, one warning covers all
of them: there is one for each reason, naming the repositories. A workflow GitHub
does not know has not reached the default branch, so it counts as no run.

### Where the names live

The strand says which variables, secrets and workflow a unit needs, through a
small optional interface, `Needer`, like `Itemizer`. `status` knows no Terraform name, so
the next unit that needs a secret only lists it.

## Risks / Trade-offs

- [Status gets slower] → about the time of three requests, since repositories
  are asked together, and none for repositories without the unit.
- [Reports differ between runs on unchanged files] → the spec now says the same
  files and the same state on GitHub.
- [Variables come with their values] → frip reads the names and drops the rest;
  a test looks for a value in the output.
- [Tests must not reach GitHub] → they use a fake `gh`: a copy of the test
  binary, so they run on Windows too.
