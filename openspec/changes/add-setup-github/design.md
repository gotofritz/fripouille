# Design

## Context

What each step can be done with, as documented in December 2026:

| Step | How |
| --- | --- |
| Workspace | HCP Terraform API, with a user token |
| HCP token | the same API; a user token can create another, shown once |
| Variables, secrets | `gh variable set`, `gh secret set` |
| GitHub token | no API. The form takes a name, description, owner, expiry and permissions from its link, but not the repository |

So one step stays by hand: choosing the repository in GitHub's form and copying
the token.

The two repositories set up so far use the organization `gotofritz` and
workspaces called `<repository>-workspace`.

## Goals / Non-Goals

**Goals:**

- One command per repository, safe to stop and to run again.
- No token printed, written to a file by frip, or put on a command line.

**Non-Goals:**

- Copying the unit's files into a repository that lacks them (#16).
- Checking that the setup works: `frip status` does.
- Planning, applying, or starting a workflow.
- Moving state that is on a laptop: the workspace starts empty, and the import
  blocks adopt what exists.
- Private repositories.

## Decisions

### `frip setup <strand>`

It changes things, so it is a command of its own, not part of `status`. The
argument is a strand, as for `adopt`. Only github needs something; `make` is
refused with that reason.

### Look, show, ask once, do

All reading comes first, then one list and one question. The default answer is
no. Without a terminal frip refuses, since a token has to be pasted.

Steps run in the order shown, and each is skipped when its result exists. When
one fails, frip stops and says what was done; the next run goes on from there.

*Alternative:* undo everything on a failure. Rejected: more to go wrong than
running it again. The one exception is an HCP token GitHub did not save. Nobody
can read it again, so frip deletes it.

### The workspace

Its name is the value of `TF_WORKSPACE` when that is set, else `--workspace`, else
`<repository>-workspace`, with the dots of `gotofritz.github.io` as dashes. The
organization is `TF_CLOUD_ORGANIZATION`, else `--org`, else the only one the user
is in, else a question.

A workspace that exists is used only when it is this repository's: `TF_WORKSPACE`
names it, or it holds no resources. Otherwise its state may be another
repository's, and Terraform would want to remove that one's settings.

An existing workspace in another mode is changed to Local. That is in the list
too.

### Tokens

| Token | Seen by frip | Life |
| --- | --- | --- |
| `terraform login`'s, on this machine | read, sent only to HCP Terraform | as it is |
| new `TF_API_TOKEN` | in memory, handed to `gh` on its standard input | 366 days |
| new `TF_GITHUB_TOKEN` | never: `gh` asks for it itself, without showing it | 366 days, GitHub's longest |

Both new ones end together, so one `--renew` a year is enough. frip prints the
date.

frip reads the login from `TF_TOKEN_app_terraform_io` or the file `terraform
login` writes. A credentials helper is not supported.

`TF_API_TOKEN` can do what the user can in HCP Terraform. The free plan has
nothing narrower that can save state. One per repository, named after it, can at
least be revoked alone. `--renew` leaves the old one there, and prints the page
where it can be deleted.

*Alternative:* ask for the GitHub token in frip, and test it before saving.
Rejected: frip would hold it, and need a dependency to hide the typing. The first
plan tests it.

### Import blocks on standard output

Terraform creates a second ruleset when it does not know of the first. frip prints
blocks for the repository, its default branch, the ruleset for the default branch
and the one called `blocked branches`. Everything else it says goes to standard
error, so `frip setup github > infra/imports.tf` works.

The ruleset for the default branch is the one called `main`, else the only one
that covers that branch, such as luthor's `protect-main`, which Terraform then
renames. Any other that covers it, as in crm-jobs, is named in a comment: it would
stay beside the shared one, so the user decides.

*Alternative:* write `infra/imports.tf`. Rejected: the file usually arrives with a
pull request, and an uncommitted copy would be in the way of it.

### Packages

- `internal/hcp`: a leaf, with the few HCP Terraform requests, on `net/http`
- `internal/ghx`: a `Writer` beside the read-only `Runner`, as in `gitx`, with two
  methods: set a variable, set a secret
- `internal/setup`: the steps, given both as interfaces

`status` keeps the read-only runner, so it still cannot change anything.

## Risks / Trade-offs

- [A wrong choice in GitHub's form: all repositories, or the wrong one] → the
  text beside the link says which to pick. The plan on the pull request fails when
  the token cannot read the settings.
- [Names exist but a value is wrong] → frip cannot see secrets. `--renew`
  replaces them.
- [The link's parameters or the API change] → the form still opens, only emptier.
  HCP Terraform's API is versioned.
- [Not testable against the real services in CI] → `httptest` for HCP Terraform
  and the fake `gh` for GitHub. Then a first run by the user on miyagi, which has
  the workflow but no variables.
