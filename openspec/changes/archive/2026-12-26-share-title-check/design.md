# Design

## Context

`internal/strand/github.go` is written for one unit: the names, the main file and the expected units are constants. `setup` treats the github strand and its settings as the same thing: every run reads the repository's settings, needs an HCP Terraform login, and refuses when the settings are not needed or not in the store. `adopt`, `status` and `update` go through the `Unitizer` and `Needer` interfaces and need no change.

The five copies of the title check:

| Repository | Check | Name of the check |
|---|---|---|
| crm-jobs, luthor | own script, 50 characters at most | `Conventional Commit title`, required |
| miyagi | commitizen from its lockfile | `Conventional Commit title`, required |
| nutrisho | commitizen from `server/`'s lockfile | `lint-title` |
| griot | commitizen through `uvx`, no checkout | `lint-title` |

## Goals / Non-Goals

**Goals:** a second github unit, and a third by adding one row.

**Non-Goals:** units that depend on a repository's languages (#57), requiring the check on `main` (#58), and parts of a workflow: a unit is a whole file, and a repository keeps its own jobs in files of its own.

## Decisions

- **The shared workflow is griot's form**: no checkout, commitizen at a fixed version through `uvx`, the title passed through the environment. It is the only one that works in a repository in any language. The job is called `Conventional Commit title`, the name three repositories already require, so nothing in their `infra/main.tf` changes. `lint-title` is required nowhere.
- **No 50-character limit.** Only two repositories have it, and luthor already makes an exception for Dependabot. Their commit hooks can keep it.
- **The blog does without it.** Its titles start with `post:`, which is not a Conventional Commit type and which commitizen refuses. The user marks it as not needed in the list. The alternative is a list of allowed types that every repository would share for the sake of one.
- **A numbered list with checkboxes, typed, not moved through with the arrow keys.** It looks like this:

  ```
  Which repositories? [x] opens a pull request there, [ ] does nothing this time.
    [x]  1  me/anklipper   adds github/pr-title
    [-]  2  me/blog        adds github/pr-title: recorded as not needed instead
    [x]  3  me/griot       adds github/pr-title, replacing .github/workflows/pr-title.yml
          me/api: nothing to add
          me/shop: skipped: github/pr-title is under not_needed in .fripouille.yml: take it out first
  Numbers tick or untick, -1 records 1 as not needed for good, all and none work too.
  Enter alone goes on (run with --all to skip this step):
  ```

  Arrow keys and the space bar need the terminal in raw mode, so a new dependency or code for each system. Typed numbers work like frip's other questions and are tested the same way. The drawing can change later without changing the behaviour.
- **The list comes before the changes, and the question stays.** The changes are then shown for the ticked repositories only. Enter in the list goes on to the question and opens nothing by itself, since Enter means no everywhere else in frip.
- **All ticked at first**, because a rollout is to nearly every repository. `none` serves the opposite case.
- **A third state, `[-]`, for "never here".** Unticking may mean "not today", so frip does not remember it. Typing `-2` marks the second repository as doing without, and its pull request adds the unit to `not_needed`. The alternative, a question about the unticked ones after the list, gets one answer for repositories that differ, or a question for each.
- **Recording it is a pull request too**, from GitHub's default branch, on a `frip/setup-` branch like the others. So the same rules hold: one open at a time, the local copy untouched, and it merges by itself where `main` requires checks. It takes effect once merged, and in `frip status` once pulled.
- **Only `frip setup --pr` in the root writes `not_needed`.** Taking an entry out stays a hand edit, since it is rare.
- **`frip update --pr` gets no list**: it only touches units a repository already has.
- **A table of units** in the github strand: name, main file, files and folders in its scope, and what it needs on GitHub. `UnitNames`, `Main`, `Units`, `Expected`, `NotUnit` and `Needs` read it.
- **An optional unit for `frip setup`**, as `frip adopt` and its reports name them. Without it, giving 14 repositories a workflow would need a Terraform login and be blocked by any missing token. The alternative, going to HCP Terraform only when the settings are missing, would stop `frip setup github` from finding a missing token. It works for make too, since it only narrows the list.
- **Outside steps and starters belong to the settings unit**, not to the strand. They run when the settings are among the units to set up: asked for, needed and in the store.
- **Replace what is not recorded, for the github strand only.** A repository's own file at a shared path is what #44 is about, and adopting is only for the copy that becomes the shared one. It is shown in the question, and a pull request that replaces files already stays open. Shared includes stay as they are: a `Makefile` may use a target that only the repository's own include has.

## Risks / Trade-offs

- [A repository's better copy is replaced] → the question and the pull request name the file, the pull request waits for the user, and `not_needed` keeps the file.
- [Dependabot updates `setup-uv` in each copy, which then counts as modified] → as with `terraform.yml` today: adopt the update in one repository, then `frip update --pr`.
- [Dependabot's own titles may fail the check, in a repository where it does not use a type] → set `commit-message.prefix` in that repository's `dependabot.yml`.
- [Pushing a workflow over HTTPS needs the `workflow` scope, and GitHub refuses without it] → frip reports the refusal, and the guide names `gh auth refresh -s workflow`.

## Migration Plan

After the merge, the user:

1. runs `frip adopt github pr-title` in fripouille, and commits and pushes `.fripouille.yml`
2. runs `frip setup github pr-title --pr` in the root, and marks the blog as not needed: 14 pull requests, of which those that only add the file merge by themselves where `main` requires checks

The five that replace a copy stay open, and so do the ones in repositories that require no checks. Undoing it is reverting a pull request.
