# Design

## Context

`.fripouille.yml` lists, under `synced`, each unit a repository has and the path of its main file. A unit can hold more than that file; which files, only the tables in `internal/strand` say. Hooks run on bash 3.2 with `jq`, without a YAML parser, and in repositories where frip is not installed.

## The rule

This section goes in `.agents/rules/common.md`, after "Workflow":

```markdown
## Files shared through frip

frip copies some files into several repositories. `.fripouille.yml` lists them under `synced`, by main file. With `mk/<name>.mk` goes `mk/<name>/`; with a skill, its folder; with `github/settings`, all of `infra/` except `main.tf` and `imports.tf`, and `terraform.yml`. You don't need frip or its repository to work here.

- Never change a shared file, or `synced`, as part of other work.
- Makefile: settings go above the `include` lines, own targets below them, each with a `## ` help text. Before you add a target, look in `make help` and in the settings at the top of `mk/*.mk`.
- `qa: my-check`, without a recipe, adds to a shared target. A recipe would replace the shared one: ask first.
- An improvement that every repository should get: propose it to the user. If they agree, make it in a PR of its own, on a branch such as `chore-frip-make-python`, and name no repository in it. Tell them to run `frip adopt make python --pr` after the merge.
- Something shared is missing, such as a first Makefile: ask the user to run `frip setup make --pr`. Don't copy it from another repository.
```

The headers of the includes say: "Managed by frip: change it only in a pull request of its own, then run `frip adopt make common --pr`. A repository's own targets go in its Makefile."

## Decisions

- **The hook refuses; it does not ask.** Claude Code also lets a hook put the edit to the user. An agent working while the user is away would then stand still, over an edit that nearly always belongs in the repository's own file. After a refusal it reads the reason and goes on.
- **A branch lets the edit through.** Improvements start in a repository, so there has to be a way. A shared change already needs a pull request of its own, so the branch's name can say what it is for: a slug that starts with `frip-`. An environment variable, as `check-tdd.sh` has, cannot be set in a session that is running. An agent could take such a branch without asking, but not by accident, and the pull request shows it.
- **fripouille has the same rule.** Most shared files start here, so their branches are named `…-frip-…` too. An exception would need the hook to name a repository.
- **The hook has its own table of what a unit holds**, by unit key, and looks only at the units under `synced`. A Go test runs the hook on every entry of every unit's `Scope`, so a new unit that the hook does not know fails the build. The alternative, to list every file in `.fripouille.yml`, changes its format and is out of date when a unit gets a file.
- **It goes in `agents/common`**, with the rule that explains it. A unit of its own would need an import in every `AGENTS.md` as well as the entry in the settings.
- **`.fripouille.yml` is not blocked.** `components` and `not_needed` are for people to edit, and the hook does not see which part an edit is in.

## Risks / Trade-offs

- [The hook only sees `Write` and `Edit`] → it is a guard rail, as `check-tdd.sh` is. `frip status` finds the rest.
- [A session on a detached HEAD has no branch] → refused, as on any other branch that is not for shared files.
- [Without `jq` or `.fripouille.yml`] → the edit goes through: a hook that cannot tell must not stop all work.

## Migration Plan

1. Merge, install the new frip, then run `frip adopt agents/common make/common make/go --pr` here.
2. Run `frip update --pr` over every repository.
3. One pull request in each repository adds the hook to `.claude/settings.json` and takes out of `AGENTS.md` what the rule now says. The entry comes after the script, because a hook without its script fails at every edit.
