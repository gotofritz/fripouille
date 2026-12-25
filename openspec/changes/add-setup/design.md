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

`update` already does the file half: it takes a version from the store and commits
it on a new branch through `gitx.Writer`, without touching what is checked out.

## Goals / Non-Goals

**Goals:**

- One command per strand and repository, safe to stop and to run again.
- No token printed, written to a file by frip, or put on a command line.

**Non-Goals:**

- Merging a repository's older files into the new ones, such as a single
  `infra/repository.tf`, or a `Makefile` with targets that now come from an include.
  frip names them.
- Creating a repository, or its manifest (#17).
- Checking that the setup works: `frip status` does.
- Planning, applying, pushing, or starting a workflow.
- Moving state that is on a laptop: the workspace starts empty, and the import
  blocks adopt what exists.
- Private repositories, for github.

## Decisions

### `frip setup <strand>` means "give this repository the strand"

An earlier draft had only `frip setup github`, for the part outside the files. It was
lopsided: `make` has no such part, and the files still had to be copied by hand.

*Alternative:* let `update` add missing units (#16). Rejected: an update from the root
would then start new things in every repository. Adding a strand is a decision for one
repository, and github needs questions answered.

### Which units

The units `status` calls missing: those the strand expects, the store has, no
folder above holds, and `not_needed` does not name. For make that is per component:
the one with the current folder, or `--component`. A component with no Makefile also
gets `make/common`, since it is about to have one.

A unit that is there but not recorded is not missing. frip says to use `adopt`.

### Files already in the way

miyagi has no settings unit, but has an older `infra/versions.tf` and workflow. Those
paths belong to the unit, so the branch replaces them. The question names each one,
and the old content stays in git.

### Starters

A repository's own files are written once, only when there are none, and are never
recorded as synced.

- **make**: a `Makefile` with one `include` line per unit. Some includes stop without a
  setting (`BIN ?= $(error ...)` in `go.mk`). The starter has a commented line for
  each of those, found by that pattern. frip does not guess a value: a wrong one would
  build the wrong thing, and make says what is missing.
- **github**: `main.tf` with the repository's name, description, topics, features,
  default branch and required checks as they are on GitHub, and `imports.tf`. The first
  plan then shows only what the house rules change.

When an existing `Makefile` lacks the `include` lines, or a committed `.tf` file
already manages a `github_repository`, no starter is written: two definitions of one
repository would fight. frip prints what the starter would hold, for the user to
merge, and names the files. This is the case for luthor, crm-jobs, miyagi, nutrisho and
the blog.

`main.tf`'s arguments have to match the module's variables, which are content of the
unit and not of frip. A test checks them against this repository's own module.

### Look, show, ask once, do

All reading comes first, then one list and one question. The default answer is no.
Without a terminal frip only prints the list, as `update` does. `--yes` goes ahead
without asking, but not when a GitHub token has to be pasted.

The outside steps come first and the branch last, so a branch means that everything
else is there. Each step is skipped when its result exists; for the files that is the
unit, or the branch `frip/setup-<strand>`, which has no date for this reason. When a
step fails, frip stops and says what was done.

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

### Import blocks

Terraform creates a second ruleset when it does not know of the first. `imports.tf`
has blocks for the repository, its default branch, the ruleset for the default branch
and the one called `blocked branches`.

The ruleset for the default branch is the one called `main`, else the only one
that covers that branch, such as luthor's `protect-main`, which Terraform then
renames. Any other that covers it, as in crm-jobs, is named in a comment: it would
stay beside the shared one, so the user decides.

### Packages

- `internal/hcp`: a leaf, with the few HCP Terraform requests, on `net/http`
- `internal/ghx`: a `Writer` beside the read-only `Runner`, as in `gitx`, with two
  methods: set a variable, set a secret
- `internal/setup`: the plan and the steps, on the store, `gitx.Writer` and, for
  github, the two above as interfaces
- `internal/strand`: the starters, as functions of plain data. An interface would
  hide that the two have nothing in common: one needs the includes, the other the
  settings on GitHub

`status` keeps the read-only runner, so it still cannot change anything.

## Risks / Trade-offs

- [A wrong choice in GitHub's form: all repositories, or the wrong one] → the
  text beside the link says which to pick. The plan on the pull request fails when
  the token cannot read the settings.
- [Names exist but a value is wrong] → frip cannot see secrets. `--renew`
  replaces them.
- [The link's parameters or the API change] → the form still opens, only emptier.
  HCP Terraform's API is versioned.
- [A new Makefile that does not run at once] → only for includes that need a
  setting, and its first line says which.
- [Not testable against the real services in CI] → `httptest` for HCP Terraform
  and the fake `gh` for GitHub. Then a first run by the user on miyagi, which has
  the workflow but no variables.
