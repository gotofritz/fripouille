# frip user guide

`frip` keeps the tooling in your repositories in sync. This guide explains how
it works, how to do the usual tasks, and what each command does.

`[TBD]` marks a part that is not designed or not built yet.

## Contents

- [Introduction](#introduction)
  - [The main idea](#the-main-idea)
  - [What frip expects](#what-frip-expects)
  - [Architecture](#architecture)
  - [How an improvement travels](#how-an-improvement-travels)
- [Before you start](#before-you-start)
  - [Install frip](#install-frip)
  - [Install yq](#install-yq)
- [How to](#how-to)
  - [Onboard a folder of repositories](#onboard-a-folder-of-repositories)
  - [Bring a repository onto the shared units](#bring-a-repository-onto-the-shared-units)
  - [Improve something once and copy it everywhere](#improve-something-once-and-copy-it-everywhere)
  - [Resolve an update conflict](#resolve-an-update-conflict)
  - [Start a new repository](#start-a-new-repository)
  - [Ask questions with yq](#ask-questions-with-yq)
  - [Rename a repository](#rename-a-repository)
  - [Leave a repository out](#leave-a-repository-out)
  - [Stop managing a repository](#stop-managing-a-repository)
  - [Back up the store, or use it on another machine](#back-up-the-store-or-use-it-on-another-machine)
- [Commands](#commands)
  - [frip init](#frip-init)
  - [frip discover](#frip-discover)
  - [frip new](#frip-new)
  - [frip status](#frip-status)
  - [frip update](#frip-update)
  - [frip adopt](#frip-adopt)
  - [frip provision](#frip-provision)
  - [frip forget](#frip-forget)
  - [frip doctor](#frip-doctor)
  - [frip version](#frip-version)
- [Files and settings](#files-and-settings)
  - [The config](#the-config)
  - [The hub](#the-hub)
  - [The instance file](#the-instance-file)
  - [Shared includes](#shared-includes)
  - [GitHub settings](#github-settings)
  - [Shared workflows](#shared-workflows)
  - [Agent setup](#agent-setup)
  - [Tool settings](#tool-settings)
  - [Documents](#documents)
- [Glossary](#glossary)

## Introduction

### The main idea

If you have a dozen repositories, you have a dozen Makefiles that started as
copies of each other. You improve one, and the others stay as they were.

frip keeps one agreed copy of the parts that should be the same, with a version
number, and tells you which repositories have which version. When you improve
that part in one repository, you **adopt** it as the next version, and frip
**updates** the other repositories, merging it with any edits they have of
their own.

What frip can compare and copy is called a **strand**. There are five:
**make**, your Makefiles, **github**, your workflows and the repository
settings kept as Terraform, **agents**, the rules, skills and hooks of your
coding agents, **tooling**, the settings of your linters, and **docs**, the documents
for people who use a repository or want to change it.

Three things to know before you start:

- **frip does not touch your work in progress.** What it adds or updates goes to
  a new branch for you to review. Your checked-out branch, index and files stay as
  they are. Only [`frip status --pull`](#copies-behind-github) changes them, when no
  file that git tracks has unsaved changes.
- **frip changes nothing on GitHub unless you ask.** Only five commands do, and all
  ask first. With `--pr`, [`frip discover`](#discover-pull-requests),
  [`frip update`](#pull-requests), [`frip adopt`](#adopt-pull-requests) and
  [`frip forget`](#frip-forget) push a new branch and open a pull request in each repository.
  [`frip provision`](#frip-provision) sets up what the [GitHub settings](#github-settings) need. `frip status` only reads whether those
  work, and which of your copies are old.
- **frip never runs anything from your repositories.** It reads files and calls
  `git`, and [`gh`](https://cli.github.com) for what is on GitHub.

### What frip expects

frip is at an early stage, and makes a few assumptions about how you work:

- **Your repositories live under one folder**, the root, such as `~/work`. They
  can sit directly in it or a level or two down, as in `~/work/clientA/api`
  (`max_depth` in [the config](#the-config) sets how far frip looks).
- **Each project is a git repository.** If you keep worktrees side by side, as
  in `~/work/api/main` and `~/work/api/feature-x`, name the main one in
  `root_subpath`, also in the config.
- **Each part of a repository has its manifest in its own folder**: `go.mod`,
  `package.json`, `pyproject.toml` and so on. That is how frip knows what is
  there. One part at the top of the repository is fine, and so are several, such
  as `server/` and `ui/`.
- **make is the build tool.** It is the only one frip compares and keeps in sync,
  at least for now. You can still use pnpm, uv, cargo or anything else: the make
  targets call them, so that `make test` means the same thing in every
  repository.
- **Every Makefile has the same basic targets**: `help`, `lint`, `test` and
  `qa`, plus `install` for Go, Rust and Swift. frip reports the ones that are
  missing.
- **What is shared lives in `mk/`**, and what is the repository's own stays in
  its `Makefile`. See [Shared includes](#shared-includes).
- **GitHub settings are Terraform in `infra/`**, if you want them in sync, and
  the repository is public. See [GitHub settings](#github-settings).
- **Skills live in `.agents/skills/`**, and shared rules in `.agents/rules/`, if you
  want your agents to work the same way everywhere. See [Agent setup](#agent-setup).
- **You have `gh`**, signed in with `gh auth login`, if you want `frip status` to
  check those settings and say which copies are old, or `--pr` to open pull requests.

Your repositories do not have to look like this on the first day. A repository
without a Makefile can still be registered, and
[Onboard a folder of repositories](#onboard-a-folder-of-repositories) takes you
there step by step.

### Architecture

```mermaid
flowchart LR
    you([You]) --> frip
    config["Config, optional<br/>~/.config/fripouille/fripouille.yml"] -. settings .-> frip

    subgraph root["Root: the folder with your repositories"]
        api["api<br/>.fripouille.yml<br/>Makefile, mk/*.mk"]
        worker["worker<br/>.fripouille.yml<br/>Makefile, mk/*.mk"]
    end

    subgraph store["Store: a git repository frip owns"]
        hub["hub.yml<br/>root, known repositories,<br/>ignored list, versions"]
        units["units/make/go/1, 2, 3...<br/>content of each version"]
    end

    frip -- "discover, status: read" --> root
    api -- "adopt: committed files" --> frip
    frip -- "setup, update: new branch" --> worker
    frip <-- "what frip knows" --> hub
    frip <-- "versions" --> units
```

- The **root** is the folder your repositories live in.
- A repository frip knows about is an **instance**. It has a small file of its
  own, `.fripouille.yml`, which says what the repository is for and which
  versions it has.
- The **store** is a separate git repository that belongs to frip. It holds the
  **hub** (what frip knows) and the content of every version.
- A repository is split into **components**, the folders with a manifest such
  as `go.mod` or `package.json`. A repository with a server and a web client
  has two.
- What gets a version is a **unit**. For make, that is a shared include such as
  `mk/go.mk`, together with its helper files in `mk/go/`. For github, it is the
  repository's settings with the workflow that applies them. For agents, it is a
  skill with its rule and its hooks.

The [glossary](glossary.md) has every term.

### How an improvement travels

```mermaid
sequenceDiagram
    actor You
    participant api as api (repository)
    participant frip
    participant Store
    participant worker as worker (repository)

    You->>api: edit mk/go.mk and commit
    You->>frip: frip adopt make go
    frip->>api: read the committed files
    frip->>Store: save as make/go version 2 and commit
    frip->>api: record version 2 in .fripouille.yml
    You->>api: commit .fripouille.yml

    You->>frip: frip status
    frip->>worker: read
    frip-->>You: worker: unit go is behind (synced 1, latest 2)

    You->>frip: frip update
    frip->>Store: read versions 1 and 2
    frip->>worker: read the committed files
    frip-->>You: show the merged diff and ask
    You->>frip: yes
    frip->>worker: commit on a new branch, frip/update-...
    You->>worker: review, push, open a pull request
```

## Before you start

### Install frip

frip needs `git`. To build it you also need Go 1.26 or newer:

```bash
git clone https://github.com/gotofritz/fripouille.git
cd fripouille
make install    # to $(go env GOPATH)/bin, ~/go/bin by default
frip version
```

If `frip` is not found, add Go's bin directory to your `PATH`:

```bash
export PATH="$PATH:$(go env GOPATH)/bin"
```

There are also ready-made binaries for macOS, Linux and Windows on the
[releases page](https://github.com/gotofritz/fripouille/releases).

### Install yq

Install [yq](https://github.com/mikefarah/yq) as well. frip does not need it,
but `frip status` and `frip discover` print YAML about all your repositories,
and yq gets you the few lines you want:

```bash
brew install yq     # macOS and Linux; others are in yq's own README
frip status | yq '.by_instance | keys'
```

```yaml
- api
- docs
- web
- worker
```

There are more examples in [Ask questions with yq](#ask-questions-with-yq).
They are written for version 4 of the yq linked above. Some Linux distributions
package a different tool under the same name.

## How to

The examples use a folder `~/work` holding `api` and `worker` (Go command-line
tools), `web` (TypeScript) and `docs` (no code).

### Onboard a folder of repositories

Do this once, to go from a folder of unrelated repositories to one frip knows.

1. **Set frip up.** Run this in the folder your repositories live in, and press
   enter twice to take the suggestions:

   ```bash
   cd ~/work
   frip init
   ```

2. **Register the repositories.** For each new one, frip asks whether to create
   its `.fripouille.yml`, ignore it from now on, or skip it for now. A
   repository with uncommitted changes has to be dealt with first.

   ```text
   $ frip discover > /dev/null
   api is new (components: . (cli)). [c]reate .fripouille.yml, [i]gnore, [s]kip? c
   docs is new (components: none). [c]reate .fripouille.yml, [i]gnore, [s]kip? i
   ```

   The report goes to standard output, so `> /dev/null` leaves only the
   questions.

   If they are on GitHub, `frip discover --pr` opens a
   [pull request](#discover-pull-requests) in each one instead, and uncommitted
   changes do not matter. In the next step, you then review, merge and pull.

3. **Review and commit each `.fripouille.yml`.** frip lists the repositories
   where it made one. Correct any [tags](#tags) it got wrong, and add those it could
   not work out. None is right for some components, such as a library:

   ```bash
   frip status | yq '.by_instance | map_values(.components | map_values(.tags))'
   ```

4. **Decide what should be shared.** See which repositories have which targets,
   and pick the one with the best version of them:

   ```bash
   frip status | yq '.by_strand.make.targets'
   ```

5. **Write the shared includes** in that repository, as described in
   [Shared includes](#shared-includes). Check that everything still works,
   commit, and make them version 1:

   ```bash
   cd ~/work/api
   frip adopt make common
   frip adopt make go
   git add .fripouille.yml
   git commit -m "chore: track the shared makefiles with frip"
   ```

6. **Move the other repositories over**, one at a time, as in the next section.
   `frip status` shows what is left:

   ```bash
   frip status | yq '.by_instance | with_entries(select(.value.issues)) | map_values(.issues)'
   ```

   ```yaml
   worker:
     - 'make .: missing units common, go'
     - 'make .: missing targets help, install, lint, qa'
   ```

[TBD] An agent skill that moves a repository over for you
([#21](https://github.com/gotofritz/fripouille/issues/21)).

### Bring a repository onto the shared units

`frip update` also gives a repository the units it is missing, of every strand. You can
take one strand at a time, as the next sections do, or everything at once.

#### The shared includes

1. **Run it in the repository.** It takes the latest versions from the store and
   puts them on a new branch, with their versions recorded in `.fripouille.yml`:

   ```text
   $ cd ~/work/worker && frip update make
   scope: worker
   worker:
     [x]  1  make/common  adds version 1
     [x]  2  make/go      adds version 1
   Numbers tick or untick, the name of a repository all of its rows, and all and none every one.
   Enter alone goes on (run with --yes to skip this step):

   worker/.: make/common: added, version 1
   worker/.: make/go: added, version 1
   ...
   Makefile is yours, so frip leaves it alone. Add these lines to it, and take out the targets the includes now have:

   include mk/common.mk
   include mk/go.mk
   Create the update branch in worker? [y/N] y
   worker: created branch frip/update-2026-12-25-1
   ```

   It does every component of the repository, such as `server` and `ui`, in one go.
   Where a component has code and no `Makefile`, it gets one too, with those lines and a
   commented line for each setting an include cannot do without. When the top folder has
   `mk/common.mk`, the line in `server/Makefile` is `include ../mk/common.mk`.

2. **Trim the Makefile**, on that branch. Add the settings and `include` lines,
   and delete the targets that now come from the includes. Keep the ones that are
   the repository's own:

   ```make
   BIN := worker

   include mk/common.mk
   include mk/go.mk
   ```

3. **Check that it works**, for example with `make help` and `make qa`. If you
   renamed or dropped a target, look for its old name in CI and the docs.

4. **Commit, push and merge.** There is nothing to `adopt`: the versions are
   recorded already.

`frip update make --pr` does steps 1 and 4 on GitHub: it opens the pull request, with
the lines to add in its description. Fetch its branch to trim the `Makefile`. In the
root, it does this for every repository that lacks something.

If the repository already has a `mk/go.mk`, frip leaves it alone and says so. When
it is the same as the store's latest version, `frip adopt make go` records it.
When it differs, `adopt` refuses: delete your copy and commit that, run
`frip update make`, and redo your changes on top.

#### The shared agent setup

`frip update agents` gives a repository the [rules, skills and hooks](#agent-setup)
it is missing. What is left is to take out what the repository said for itself, and an
agent can do that.

1. **Open the pull request**, in the repository:

   ```bash
   cd ~/work/worker && frip update agents --pr
   ```

   It stays open, and its description lists the lines to add to `AGENTS.md` and the
   hooks to run from `.claude/settings.json`.

2. **Add the imports** at the top of `AGENTS.md`. From then on, `frip update` adds those of new
   rules.

3. **Take out of `AGENTS.md` what the shared rules now say.** Keep what is only about
   this repository: what it is for, its architecture, and where it differs from a
   shared rule.

4. **Run the hooks** from `.claude/settings.json`. If it has a `statusLine`, move that
   to [your own settings](#a-status-line).

5. **Remove old copies**: a skill kept as one file, such as `.claude/skills/tdd.md`,
   the tests of hooks that are now shared, and what `troglodyte` replaces: the
   `caveman` skills and hooks, with their lines in `.claude/settings.json`.

6. **Check it.** `frip status --agents` has no issue left for the repository. Then merge.

Do one repository first, and look at how your agent works in it before the others.

#### The shared tool settings

`frip update tooling` gives every component of a repository the [tool settings](#tool-settings)
it is missing. In the top folder that includes the lines frip shares or writes in `.gitignore`,
`.pre-commit-config.yaml` and `.github/dependabot.yml`. Run `frip update tooling --pr` in the root
to do all repositories together.

1. **Open the pull request**, in the repository:

   ```bash
   cd ~/work/worker && frip update tooling --pr
   ```

   For Go, it replaces the `.golangci.yml` that is there. For Python,
   Swift and TypeScript, it adds the shared files, and its description has the lines to add
   to your own.

2. **Add the lines** on the pull request's branch. For Python it is one, at the top of
   `.ruff.toml`:

   ```toml
   extend = "ruff.shared.toml"
   ```

   If ruff's settings are in `pyproject.toml`, move them to a new `.ruff.toml` first: the
   names of the tables lose their `tool.ruff`, so `[tool.ruff.lint]` becomes `[lint]`.

   For TypeScript, the description also has the packages to install.

3. **Take out what the shared file now says.** Keep your exceptions, and write the rules
   of your own under `extend-select`: `select` replaces the shared list.

4. **Run `make lint`** (for a browser extension, `make qa`), and correct what it finds. If that is too much for one pull
   request, keep `select` for now with the rules you had, and add the others later.

5. **Merge.** `frip status --tooling` then has no issue left for the repository.

#### The documents

`frip update docs` gives a repository the shared `CONTRIBUTING.md`, a licence if it has
none, and a first version of the [documents](#documents) it lacks.

1. **Open the pull request**, in the repository, or in the root for all of them:

   ```bash
   cd ~/work/worker && frip update docs --pr
   ```

2. **Write the documents it started**, on its branch, and delete the line in each that says
   it is still to be written. If your own `CONTRIBUTING.md` was replaced, move what only this
   repository needs to `docs/developer-guide.md`.

3. **Bring the README into shape**: a short paragraph, a screenshot, and the links that the
   description lists. What else it has goes in the two guides.

4. **Merge.** `frip status --docs` then has no issue left.

### Improve something once and copy it everywhere

When a coding agent has the context, such as after a fix, type `/share-improvement`
there. The agent writes the lesson in the shared file it belongs in, as part of its pull
request, and gives you the two commands to run after the merge: `frip adopt … --pr` in that
repository, then `frip update --pr` in the root. It needs no explanation of frip, and the
commands are in the pull request too. It does not run them itself.

The rest of this section does the same by hand. Say you improve the `lint` target in `api`,
and want it in every Go repository.

1. **Make the change in the shared include**, `mk/go.mk`, not in the `Makefile`.
   Test it there, and commit it. If Claude Code makes the edit, [a hook](#agent-setup)
   reminds it that the file is shared.

2. **Adopt it** as the next version:

   ```text
   $ cd ~/work/api
   $ frip adopt make go
   adopted make/go from api/. as version 2
   .fripouille.yml updated, uncommitted: review and commit it
   ```

   If frip says to update first, `api` did not have the latest version. Run
   `frip update` there, merge the branch, and adopt again.

   On GitHub, merge your change first, then run `frip adopt make go --pr`. It
   [opens the pull request](#adopt-pull-requests) that records the version.

3. **See who is behind:**

   ```bash
   cd ~/work
   frip status | yq '.by_instance | with_entries(select(.value.issues)) | map_values(.issues)'
   ```

   ```yaml
   worker:
     - 'make .: unit go is behind (synced 1, latest 2)'
   ```

   A repository that has edits of its own shows as `modified` instead, as in
   `unit go is modified (synced 1, latest 2)`. When the latest version is
   newer, `frip update` covers it all the same.

4. **Update them.** Outside a repository, `frip update` covers all of them. It
   shows each diff and asks before creating a branch:

   ```text
   $ frip update
   scope: every instance under ~/work: api, docs, web, worker
   ...
   worker/.: make/go 1 -> 2: merged
   ...
   Create the update branch in worker? [y/N] y
   worker: created branch frip/update-2026-12-25-1
   ```

   Then push each branch and open a pull request yourself.

If the repositories are on GitHub, run `frip update --pr` in step 4 instead, and there
is nothing to push. It asks once, opens all the pull requests, and lets GitHub merge
those whose checks pass:

```text
$ frip update --pr
scope: every instance under ~/work: api, docs, web, worker
...
Open a pull request in me/web, me/worker? They merge by themselves when their checks pass. [y/N] y
web: opened https://github.com/me/web/pull/12
    ✅ merges when its checks pass
worker: opened https://github.com/me/worker/pull/8
    left open: main requires no checks, so it is for you to merge
```

See [Pull requests](#pull-requests) for which ones stay open.

A repository's own edits to the include are kept: frip merges the new version
into them.

### Resolve an update conflict

When a repository and the new version changed the same lines, frip leaves that
unit alone, says where the conflict is, and carries on with the others. To
settle it, take the latest version from the store and redo your edit:

```bash
cd ~/work/worker
git switch -c chore-update-go-include
cp -R ~/.local/share/fripouille/units/make/go/2/. mk/
git add mk
git commit -m "build: take version 2 of the shared Go makefile"
frip adopt make go    # records version 2
```

Then make your edit again and commit it, together with `.fripouille.yml`.
Better still, ask why the repository needs it. If the others would benefit,
adopt it. If it is a real difference, turn it into a variable the `Makefile`
sets, or define that target in the `Makefile`.

If the new version removed helper files, delete them by hand: `cp` does not.

### Start a new repository

`frip new` makes the repository with the shared files, and an agent or you put the code in.
There is no template: a repository that you use and improve is a better example than one
that nobody runs.

1. Make it, with its language and [tags](#tags):

   ```bash
   frip new other-tool go cli
   ```

   `frip new` alone asks for both, and lists the units for you to untick.
2. Start your agent in the new folder, and name the repository to follow. For example:

   > Read `~/work/timbuktu`. Start an app here that is built the same way: layout, commands,
   > configuration, tests. Leave out everything about what timbuktu does. Copy no data,
   > secrets or history. Follow `AGENTS.md`, fill in the `Makefile` and the documents, and
   > stop when `make qa` passes.

   The shared rules, skills and hooks are there already, so the agent works by them from
   the start. Until there is code, `make qa` fails.
3. Commit the code, and put the repository on GitHub with the command that `frip new` printed:

   ```bash
   gh repo create other-tool --public --source . --push
   ```

4. Run `frip provision` in it, for its [GitHub settings](#github-settings). Do this after the first
   push: once they are in use, `main` takes pull requests only.

From then on `frip update` keeps it current, like the others.

### Ask questions with yq

`frip status` tells you about every repository at once. Pipe it to
[yq](#install-yq) to ask one thing.

**Which repositories does frip know?**

```bash
frip status | yq '.by_instance | keys'
```

**What are the components of each?** If [a tag](#tags) is missing, declare it in the
repository's `.fripouille.yml`.

```bash
frip status | yq '.by_instance | map_values(.components | map_values(.tags))'
```

**Which have an empty component list?** They hold no manifest and no Makefile:
documentation, for example, or a language frip does not detect.

```bash
frip status | yq '.by_instance | with_entries(select(.value.components | length == 0)) | keys'
```

**Which need attention, and why?**

```bash
frip status | yq '.by_instance | with_entries(select(.value.issues)) | map_values(.issues)'
```

**Which are not registered yet?**

```bash
frip status | yq '.new | keys'
```

**Which have a Go component?** This prints their folders, ready for a loop.

```bash
frip status | yq '.by_instance[] | select([.components[].languages[]] | contains(["go"])) | .path'
```

**Which components have an `install` target?**

```bash
frip status | yq '.by_strand.make.targets.install'
```

**Which version of each unit does everyone have?** Versions are in the
full report, so this one needs `--verbose`.

```bash
frip status --verbose | yq '.by_instance | map_values(.strands[].components[].units | map_values(.version))'
```

Run these from the root. Inside a repository, `frip status` covers only that
one. If you prefer `jq`, add `--format json`.

### Rename a repository

frip has no command for this. Say `old` becomes `new`:

1. **Rename it on GitHub.** Its secrets, variables, pull requests and HCP Terraform workspace
   stay as they are. Leave the variable `TF_WORKSPACE` alone, even if it has the old name: that
   workspace holds the state.

   Without [`github/settings`](#github-settings), do it on GitHub, under Settings, General.
   With it, change `name` in `infra/main.tf` in a pull request, and the merge renames the
   repository:

   ```hcl
   module "old" {
     source = "./modules/repository"

     name = "new"
   ```

   This needs version 5 of `github/settings` or later: before that, the plan fails and says
   that `new` is not public. Run `frip update github settings --pr` first.

   If you have renamed it on GitHub already, merge the same change before any other in
   `infra/`. Otherwise Terraform can give the repository its old name back.

   The label in `module "old"` can stay. To change it too, delete `infra/imports.tf`, which
   uses it, and add this to `main.tf`. Without it, Terraform plans to destroy the repository's
   settings and make new ones:

   ```hcl
   moved {
     from = module.old
     to   = module.new
   }
   ```

   Read the plan before you merge: it must say `0 to add` and `0 to destroy`.

2. **Look for the old name in the repository**, such as in the README's badges and links:
   `git grep -n old`. Look in your other repositories too. GitHub redirects links and git,
   but not the address of a GitHub Pages site, or a `uses:` line that names an action in the
   repository.

3. **Point your copy at the new address**, and let frip record it:

   ```bash
   cd ~/work/old
   git remote set-url origin git@github.com:you/new.git
   frip discover > /dev/null
   ```

4. **Rename the folder, if you like.** frip calls a repository by its folder, so until then
   it is still `old` in `frip status` and `frip update`. Afterwards, `frip discover` records
   `new`, and `frip forget` removes the entry whose folder is gone:

   ```bash
   cd ~/work && mv old new
   frip discover > /dev/null
   frip forget old
   ```

   Versions adopted from it keep `from: old` in [`hub.yml`](#the-hub). That matters only if
   the repository has the [Dependabot block](#dependabot), which goes by that name to tell which
   shared files started there. Then change each `from: old` to `from: new`, and commit that in
   the store.

Don't give another repository the old name: GitHub's redirects stop when you do.

### Leave a repository out

Answer `i` when `frip discover` asks about it. To leave out a whole folder, or
everything that matches a pattern, edit the `ignored` list in the
[hub](#the-hub) and commit it.

To undo it, run `frip discover` inside the ignored repository and answer yes.
frip then offers to register it:

```text
$ cd ~/work/docs && frip discover > /dev/null
/home/me/work/docs is ignored by "/home/me/work/docs" in the hub. Stop ignoring it? [y/N] y
```

If the entry has wildcards, everything else it matches comes back too.

### Stop managing a repository

Run `frip forget` in it, or name it from anywhere else:

```text
$ frip forget docs
docs: delete /home/me/work/docs/.fripouille.yml, and ignore the folder from now on. Go ahead? [y/N] y
forgot docs
deleted /home/me/work/docs/.fripouille.yml: commit that when you are ready
to take it back, restore that file with git, then run frip discover in the folder
```

To have nothing to commit, add `--pr`: the file then goes in a pull request.

The repository keeps its `mk/` files and everything else frip copied there. They
still work, and are its own from now on: they just stop getting updates. Versions
adopted from it stay in the store.

If you deleted the folder, `frip forget docs` removes the entry that `frip discover`
reports as missing.

### Back up the store, or use it on another machine

The store is an ordinary git repository, and frip commits to it but never
pushes. Give it a remote, and push whenever you like:

```bash
cd ~/.local/share/fripouille
git remote add origin git@github.com:you/frip-store.git
git push -u origin HEAD
```

On the other machine, clone it to the same place and run `frip init`, which uses
the store it finds:

```bash
git clone git@github.com:you/frip-store.git ~/.local/share/fripouille
cd ~/work && frip init
```

The hub records one root and the paths of your repositories, so this works best
when they are in the same place on both machines.

## Commands

Every command has `--help`. All but `init`, `doctor`, `version` and `help` stop
until the store exists, and tell you to run `frip init`.

| Command | What it does | What it writes |
|---|---|---|
| [`frip init`](#frip-init) | set frip up on this machine | the store, sometimes the config |
| [`frip discover`](#frip-discover) | find repositories and register new ones | the hub, and new `.fripouille.yml` files you agree to; with `--pr`, a branch and a pull request on GitHub instead of each file |
| [`frip new`](#frip-new) | make a new repository with the units it should have | the repository, and the hub |
| [`frip status`](#frip-status) | show how the repositories compare | nothing; with `--pull`, it first pulls the default branch of old copies |
| [`frip update`](#frip-update) | bring repositories to the latest versions, and add the units they are missing | a new branch in each repository; with `--pr`, a branch and a pull request on GitHub instead |
| [`frip adopt`](#frip-adopt) | make a repository's units the next version | the store, the repository's `.fripouille.yml`; with `--pr`, a branch and a pull request on GitHub instead of that file |
| [`frip provision`](#frip-provision) | give a repository its GitHub settings | a workspace in HCP Terraform, Actions variables and secrets, and a new branch in the repository; with `--pr`, a branch and a pull request on GitHub instead of that branch |
| [`frip forget`](#frip-forget) | stop managing a repository | the hub, and deletes the repository's `.fripouille.yml`; with `--pr`, a branch and a pull request on GitHub instead of that deletion |
| [`frip doctor`](#frip-doctor) | show where frip's files are | nothing |
| [`frip version`](#frip-version) | print the version | nothing |

### `frip init`

```bash
frip init                                       # asks for the two folders
frip init --store ~/frip-store --root ~/work    # asks nothing
frip init --yes                                 # without a terminal, take the suggestions
```

Run it once per machine. It asks for two folders, suggesting defaults (press
enter to take them):

- the **store**, a git repository frip owns, `~/.local/share/fripouille` by
  default. It holds the hub and every version, and frip commits each change it
  makes there.
- the **root**, where your repositories live, the current folder by default. It
  is recorded in the hub.

If the store already exists, for example cloned from another machine, it is used
as it is.

### `frip discover`

```bash
frip discover                          # YAML on standard output
frip discover --root ~/other           # another folder than the hub's root
frip discover --format json
frip discover --create                 # without a terminal: register every new repository
frip discover --ignore                 # without a terminal: ignore every new repository
frip discover --pr                     # register with a pull request instead of a file to commit
frip discover --create --pr            # the same, without a terminal, for every new repository
```

Lists the projects under the root with their GitHub repository, branch, head
commit, status and components. A project is a folder holding `.git`, searched
for in each folder under the root and up to `max_depth` levels below it. Folders
with no project are listed under `skipped`. Warnings go to standard error.

A project with a `.fripouille.yml` is `known`; one without is `new`. On a
terminal, frip asks for each new project whether to **create** its
`.fripouille.yml` from the detected components, **ignore** it from now on, or
**skip** it. It never creates the file in a repository with uncommitted changes
(it offers retry or skip instead), and never commits it: the run ends with the
list of repositories whose new file needs your review and commit.

Without a terminal to ask on (a script, or standard input or standard error
redirected) frip does not ask. New projects are
listed on standard error and nothing under the root is written, unless you give
`--create` or `--ignore`.

Run inside an ignored folder, frip first names the entry of the `ignored` list
that matches and, on a terminal, asks whether to remove it.

Known and created projects are recorded in the hub, and the change is committed
in the store. A recorded repository whose folder is gone is reported, not
removed: [`frip forget`](#frip-forget) does that.

#### Discover pull requests

`frip discover --pr` asks the same questions, but **create** opens a pull request that
adds `.fripouille.yml`, so there is nothing for you to commit. It needs
[`gh`](https://cli.github.com), signed in with `gh auth login`.

```text
$ frip discover --pr > /dev/null
api is new (components: . (cli)). [c]reate .fripouille.yml in a pull request, [i]gnore, [s]kip? c
api: opened https://github.com/me/api/pull/12, for you to merge
waiting: api: merge https://github.com/me/api/pull/12, then run git pull; if you closed it, run frip discover --pr
```

- **It lists the components of GitHub's default branch.** Your branches and files stay
  as they are, so uncommitted changes do not matter.
- **You merge it.** frip works out the [tags](#tags) from file names, so check them first.
  The description names the components without any: add what fits on the branch.
- **Until you merge and pull, the repository is `waiting`.** `frip discover` prints the
  address and does not ask about it again. `frip status` lists it under `new`.
- **If you close the pull request**, run `frip discover --pr`: it sees that, and asks
  about the repository as a new one.
- **The next step does not have to wait for the pull.** Once it is merged,
  `frip update --pr`, run in your root, covers the repository.

A repository without a GitHub `origin` is left out with a warning. If one fails, the
others carry on, and the exit status is not zero.

#### Components

Each project is split into **components**: folders holding a manifest
(`go.mod`, `package.json`, `pyproject.toml`, `Package.swift`, `Cargo.toml`, a
Lean lakefile, an Xcode project, Terraform files), the project root included.
For each one the report gives its languages, tools (package managers, make,
docker), tags and the files that gave them away:

```yaml
by_project:
  yarkie:
    components:
      tools:
        exists: true
        languages: [python]
        tools: [uv]
        tags: [cli, htmx]           # what counts
        tags_detected: []
        tags_declared: [cli, htmx]  # in .fripouille.yml
        evidence: [tools/pyproject.toml, tools/uv.lock]
      ui:
        exists: true
        languages: [typescript]
        tools: [pnpm]
        tags: [browser-extension]
        tags_detected: [browser-extension]
        tags_declared: null         # nothing declared, so the detected ones count
        evidence: [ui/package.json, ui/pnpm-lock.yaml, ui/tsconfig.json, ui/wxt.config.ts]
```

Detection uses file names only, and only the files git reports (so
`.gitignore` applies).

#### Tags

A component's tags say what it is, and with its languages they decide which units it
should have. It can have several, or none:

| Tag | For | Detected from |
|---|---|---|
| `app` | a Mac or iOS app | an Xcode project |
| `browser-extension` | a browser extension | `wxt.config.*` |
| `cli` | a command-line tool | `main.go`, `cmd/*/main.go` |
| `django` | a Django app | `manage.py` |
| `fastapi` | a FastAPI app | never: declare it |
| `htmx` | pages made on the server, with HTMX | never: declare it |
| `starlette` | a Starlette app, and so also a FastAPI one | never: declare it |

- **Declare them in [`.fripouille.yml`](#the-instance-file)**, such as
  `.: {tags: [cli, htmx]}`. The list replaces what frip detects, so name all that fit.
- **No tag brings another.** A FastAPI app with HTMX has `fastapi`, `starlette` and `htmx`.
- **These are all there are.** frip warns about any other, and the rest of the list still
  counts.

With yq, for example to list the new projects:

```bash
frip discover | yq '.by_project | with_entries(select(.value.status == "new")) | keys'
```

### `frip new`

```bash
frip new                                  # asks for everything
frip new other-tool go cli                # a name, a language and any tags
frip new shop python django htmx
frip new notes none                       # a repository without code
frip new other-tool go cli --without docs/license,github/release-go
```

The language is `go`, `javascript`, `python`, `rust`, `swift`, `typescript` or `none`, and the
[tags](#tags) are those that frip knows. The name has lower-case letters, digits, `-` and `_`,
starts with a letter, and can have dots when the language is `none`.

frip makes the repository in the hub's root, or in `<name>/<root_subpath>` if the
[config](#the-config) has one, and records it in the hub. It has one commit on `main`, with:

- **the manifest**, with no more than its tools need, such as a `go.mod` with the module and
  the version of Go. The module's owner and the version come from your other repositories.
- **the units** that [`frip update`](#frip-update) would add, with their first files, such as
  the `Makefile`, `AGENTS.md` and `README.md`. The [GitHub settings](#github-settings) come
  later, because they need the repository on GitHub.
- **`.fripouille.yml`**, with the tags and the version of each unit.

On a terminal frip asks for what you leave out, and lists the units. Type a number to untick one,
as [here](#choosing-what-is-added), and press Enter to go on. Without a terminal, or with
`--yes`, it asks nothing and adds them all. A unit that you untick or name in `--without` goes under
`not_needed`, so that `frip status` does not call it missing.

It uses no network, and ends with what to do next. If it fails or you stop it, no folder is left.

### `frip status`

`frip status` looks at the instances under the root (repositories with a
`.fripouille.yml`, or only the current one when run inside it). It never
shows file content, and without `--pull` never writes anything, on your machine or on GitHub.

```bash
frip status                    # the summary, YAML on stdout
frip status --verbose          # every file and target, with dates and fingerprints
frip status --make --format json
frip status --github           # one strand only
frip status --pull             # pull the old copies first
```

By default it prints a summary: each instance's path, GitHub repository and
components (languages, tags and the strands they have files in), with
an `issues` list of what needs attention: a copy that is behind GitHub, missing required targets,
missing units, units that are behind, modified or unsynced, GitHub settings
that do not work, workflows `main` does not wait for, and shared agent files that
nothing uses. `new` lists repositories under the root with no
`.fripouille.yml` yet, and `missing` the known ones whose folder is gone.
`by_strand` lists each file and target with the components it is in.

`--verbose` gives the full report, described below: for each strand, the
files of each component with their last commit date and a fingerprint of
their content.

The make strand reads every `Makefile`, `makefile`, `GNUmakefile` and
`*.mk` file and splits it into targets. Some targets are required:
`help`, `qa`, `lint` and `test` everywhere, and `install` for go, rust and
swift. Each component lists its targets as `shared`, `required` or `local`, and the
required ones it lacks under `missing`. Under `by_strand`, components with
the same languages (for example `go` or `python+typescript`) are compared: each file path and required
target lists its variants, most shared first, with the components that
have each one.

A component's **units**, for make its shared includes, are listed under `units`,
each with its key (`make/go`) and a `version` state: `current`, `behind` (an older
version, unchanged), `modified` (changed since the version it has, whether or
not there is a newer one),
`unsynced` (the unit has versions but this component has none recorded) or
`untracked` (no versions yet). A shared include's targets have the kind
`shared`. A target the repository also defines itself is listed under
`overrides`. A component also has the targets of a shared include in a folder
above it, when its Makefile includes that file by its path
(`include ../mk/common.mk`, without variables). Units a component should have and does not are under
`missing_units`, once the store has a version of them, or under `not_needed` if
[the instance file](#the-instance-file) says it does without them. Required targets
it says so about are there too, and not under `missing`.

The github strand reads the files GitHub does, from the repository's top folder:
workflows, `action.yml` files, `CODEOWNERS`, and the pull
request and issue templates in `.github/`. It also reads Terraform files
(`*.tf`, `*.tfvars` and the lock file) anywhere. It compares them whole, and never
runs `terraform`. Its units, `github/settings` and the
[shared workflows](#shared-workflows), belong to the whole repository: they are
listed under component `.`. Every repository should have `github/settings`,
`github/pr-title` and `github/pr-template`, those of the languages any of its components is in, and
`github/retry` when it has a job on macOS, or say that it does not need them.

The settings also need two variables and two secrets on GitHub, and a workflow run
that applies it. For each repository that has them, `frip status` asks GitHub
about them through `gh`, and puts the answer in the unit's `setup`:

| `state` | Meaning | In `issues` |
|---|---|---|
| `working` | the names are there, and the last run after a push passed | |
| `incomplete` | a variable or secret is missing | the names |
| `failing` | the last run failed: an expired token, for example | its date and link |
| `never_applied` | no run has finished yet | yes |
| `unchecked` | GitHub could not be asked | no, a warning says why |

Without `gh`, a login or a network, the rest of the report is still complete.
A token that expires is noticed at the next run, so look at the date under
`last_run` too.

For the same repositories, `frip status` names the workflows that run on every pull
request and that `main` does not wait for, so that one can be merged before they
pass:

```text
github .: a pull request can be merged before ci.yml passes: infra/main.tf requires no job of it
```

Add the name of one of its jobs to `required_checks` in `infra/main.tf`, best one that
waits for the others. If `main` is right not to wait, list the file under
`not_required` in [the instance file](#the-instance-file). A workflow is never named
when a filter on paths can skip it, when each of its jobs has a condition, or when it is one of
[the audits](#the-audits). `--verbose` has the list in the unit's `setup`.

The agents strand reads the files that tell coding agents how to work: everything in
the top `.agents/`, `.claude/` and `.gemini/`, `.mcp.json`, and every `AGENTS.md`,
`CLAUDE.md` and `GEMINI.md`. It never reads a file with `.local.` in its name, such as
`settings.local.json`: those are yours alone. Its units are in the table under
[Agent setup](#agent-setup), and belong to the whole repository.

Having a shared file is not enough: `AGENTS.md` must import a rule, and
`.claude/settings.json` must run a hook. For what is missing there is an issue, and an
entry under `lacks` with `--verbose`:

```text
agents .: AGENTS.md lacks @.agents/rules/tdd.md
```

The tooling strand reads the shared files under [Tool settings](#tool-settings), and your
own files that use them. Its units belong to a
component, except the blocks in `.gitignore`, `.pre-commit-config.yaml` and
`.github/dependabot.yml`, which belong to
the repository and are under `.`. A unit is missing even from a component with none of these files, such as a
Python one with its settings in `pyproject.toml`. When your own file does not use
the shared one, there is an issue:

```text
tooling server: server/.ruff.toml lacks extend = "ruff.shared.toml"
```

The docs strand reads the [documents](#documents) in the top folder and in `docs/`. There is
an issue for those that are missing, those nobody has written yet, and the links that the
README lacks:

```text
docs .: missing documents changelog, screenshot
docs .: docs/user-guide.md is still to be written
docs .: README.md lacks a link to docs/user-guide.md
```

A licence that frip did not put there has the state `own`, and no issue.

The summary is made to be piped to `yq`: see
[Ask questions with yq](#ask-questions-with-yq).

[TBD] A to-do view, and a `frip check` for CI
([#20](https://github.com/gotofritz/fripouille/issues/20)).

#### Copies behind GitHub

`frip status` reads the files on your machine. If you have merged pull requests and
not pulled them, it reports issues that are solved already. So it first asks GitHub, for
every repository with an `origin` there, whether you have the latest commit of its
default branch. If not, that is the repository's first issue:

```text
behind GitHub: main has newer commits
```

A warning says how many there are. To pull them all and then see the report:

```bash
frip status --pull
```

It asks nothing, because it only moves `main` forward to what is on GitHub. It leaves a
copy alone, says why, and goes on with the others, when:

- **it has unsaved changes**: modified or staged files
- **another branch is checked out**, or none. frip does not switch branches for you
- **its `main` has commits that GitHub does not**
- **an untracked file is in the way** of a new one with the same name

Other untracked files stay as they are. A file that git ignores is replaced when GitHub has
one with the same name, as `git pull` does.

Commit, stash or push, and run it again. Inside a repository it pulls only that one. It does
not run the repository's git hooks.

`--verbose` has the answer for each repository under `copy`, with both branches. Its
`state` is `current`, `behind`, or `unchecked` when GitHub could not be asked.

### `frip update`

`frip update` brings repositories to the store's latest versions, and adds the units that
they are missing:

```bash
cd ~/work/api && frip update     # this instance only (or --here)
cd ~/work && frip update         # every instance under the root (or --all)
frip update agents               # one strand
frip update github pr-title      # one unit
frip update make --component ui  # one component, in the repository you are in
frip update --yes                # ask nothing, and add all that is missing
frip update --pr                 # open pull requests on GitHub instead
```

#### Units that are behind

For each component's `managed` unit that is behind, frip merges every file
of the unit (`mk/go.mk` and `mk/go/...`, or the files of
[GitHub settings](#github-settings)) from the version you have to the
latest one, over your committed files, so your own edits survive. Helper
files the new version adds or removes are added or removed; your Makefile,
other `.mk` files and helper files no version has are left alone. A unit
applies whole or not at all: a conflict is reported, with its lines, and
that unit stays at its version. `seeded` and `local` units are skipped.

After that, frip works out the block of [`tooling/dependabot`](#dependabot) again, and lists it when
it is not the same. It merges nothing there: an edit inside the block goes.

#### Units that are missing

frip adds every unit that [`frip status`](#frip-status) lists as missing and the store has, with
a first version of the files that are the repository's own when there are none: the
`Makefile`, `AGENTS.md`, `CLAUDE.md` and `.claude/settings.json`, the files that use the
[tool settings](#tool-settings), or the `README.md` and guides.

- **What is there stays.** frip leaves your `Makefile` alone, and prints the lines to add.
  The imports of [your `AGENTS.md`](#agent-setup) and the blocks of
  [the tool settings](#tool-settings) go in files that are there, and change no other line.
- **A file of a unit that is there and not recorded is replaced** by the shared one, and the
  plan names it. Two are left alone: a licence, and a shared include, which `frip adopt`
  records.
- **Units under `not_needed` are left out.**
- **Every component gets its own**, whatever folder you are in. One that has a shared include
  or setting from a folder above does not get a second copy. frip starts a `Makefile` only for
  code that a shared include is for: in a repository without any,
  `frip update make --component .` starts one.
- **The [GitHub settings](#github-settings) need more than files**, so frip only names the
  repositories without them. Run [`frip provision`](#frip-provision) there.

#### The branch

The result, with the `synced` versions in `.fripouille.yml`, is one
commit on a new branch `frip/update-<date>-<n>` from your head commit, made
by `frip`. Your checked-out branch, index and files are not touched,
uncommitted edits are left as they are (the plan names the files that have
them), and nothing is pushed. With `root_subpath`, a worktree for the branch
is added next to the instance folder (`p/frip-update-...` beside `p/main`).

On a terminal frip shows what each instance gets and asks before creating its
branch. Without one to ask on (a script, or standard input or standard error
redirected), it prints the plan only, unless you pass `--yes`.

See [Resolve an update conflict](#resolve-an-update-conflict) for what to do
about a conflict.

#### Choosing what is added

When something is missing, `frip update` first lists every repository it looks at, with a
checkbox for each unit or document it would add:

```text
$ cd ~/work && frip update --pr
scope: every instance under ~/work: api, blog, tools, worker
api: updates make/go 3 -> 4
  [x]  1  github/retry            adds version 1
blog:
  [x]  2  github/pr-title         adds version 2
  [x]  3  tooling/ruff in server  adds version 1
tools: nothing to do
worker: updates make/go 3 -> 4
Numbers tick or untick, the name of a repository all of its rows, and all and none every one.
Enter alone goes on (run with --yes to skip this step):
```

Type `1` to untick the first, and again to tick it. `1 3` does several, and `blog` all of that
repository. `none`, then `3`, leaves only the third. Enter alone goes on: frip shows the
changes, and asks before it writes anything.

- **Unticked means that the repository does without it.** frip writes that under `not_needed`
  in its [instance file](#the-instance-file), in the same commit as its other changes, and
  does not offer it again. `frip status` stops calling it missing once that is merged and
  pulled.
- **Updates have no checkbox.** To leave a unit at its version, see `mode` in
  [the instance file](#the-instance-file).
- **To leave everything as it is**, answer no to the question after the list.
- **To try a unit in one repository first**, run the command inside it.
- **`--yes` skips the list and the question**, and adds all that is missing. Put what a
  repository does without under `not_needed` first.

#### Pull requests

`frip update --pr` opens a pull request for each repository that is behind or
missing something, and GitHub merges it once its checks pass. It needs [`gh`](https://cli.github.com),
signed in with `gh auth login`.

- **It starts from GitHub, not from your copy.** frip fetches the default branch and
  updates that, so it does not matter which branch you are on or how old your `main`
  is. Your branches and files stay as they are, and there is no local branch to
  clean up.
- **It asks once**, after showing every plan, and says which pull requests merge by
  themselves. `--yes` skips the question.
- **One pull request at a time.** A repository where one from `frip update`,
  `frip provision`, `frip adopt`, `frip discover` or `frip forget` is still open is skipped, and
  frip prints its address.
- **What is left for you is in its description**, such as the lines for your `Makefile`
  or a hook for `.claude/settings.json`. Add them on its branch before you merge.

A pull request stays open for you, with the reason, when:

- there is something to look at or finish: a first `Makefile`, `AGENTS.md` or other file of
  your own, lines for you to add, a block in a file that had none, or files it replaces or
  removes
- the default branch requires no checks, or GitHub refuses to merge it by itself.
  That needs "Allow auto-merge", which the shared [GitHub settings](#github-settings)
  turn on
- it changes the GitHub settings and its Terraform plan shows changes, failed, could
  not be read, or has not finished. Such a repository says `waits for its Terraform
  plan` at first. Once all are open, frip waits up to five minutes for the plans, and
  prints what became of each, with the plan's address. Read the plan, then merge
- a check fails, or your rules ask for something else, such as a review. GitHub
  shows that, as frip does not wait for the checks

A repository without a GitHub `origin` is skipped with a warning. If one fails, the
others carry on, and the exit status is not zero.

`frip status` reads the files on your machine, so it still says `behind` until you
pull the merged changes: [`frip status --pull`](#copies-behind-github) does it for all of them.

### `frip adopt`

`frip adopt <strand> <name>` makes a repository's committed unit the next
canonical version of it:

```bash
cd ~/work/api && frip adopt make go            # mk/go.mk of the component you are in
frip adopt make typescript --component ui      # another component
frip adopt github settings                     # the whole repository's settings
frip adopt github pr-title                     # a shared workflow
frip adopt agents tdd                          # a skill with its rule and hook
frip adopt tooling ruff                        # ruff.shared.toml of the component you are in
frip adopt make/go github/audit-go             # several at once
frip adopt make go --pr                        # open a pull request that records it
```

The unit's files, such as the include and its helper files, as committed (commit
your edits first), are saved in the store in `units/make/go/<N>/` and committed there, and the
repository's `.fripouille.yml` records the version under `synced` (left for
you to commit). Versions are linear: adopt is refused unless the component has
the latest version, so you update first. A unit that already matches the
latest version is recorded, not added again. A single target cannot be
adopted: move it into an include.

`frip adopt github <name>` and `frip adopt agents <name>` work from any folder of the
repository, and take no `--component`. So does the adoption of a [block](#tool-settings), as
in `frip adopt tooling gitignore`: only the lines of the block become the version. `tooling/dependabot` is never adopted:
frip [works it out](#dependabot).

A symbolic link in a unit stays a link. One that points outside the repository, or to
an absolute path, is refused: it would lead nowhere in the other repositories.

To adopt several units, write each as `<strand>/<name>`, as in `.fripouille.yml`. When
one is refused, none is adopted.

#### Adopt pull requests

`frip adopt --pr` saves the version in the store and opens a pull request that records
it in `.fripouille.yml`, so there is nothing for you to commit:

```text
$ cd ~/work/api && frip adopt make go --pr
api/.: make/go: version 2
...
Adopt make/go and open a pull request in me/api? It merges by itself when its checks pass. [y/N] y
opened https://github.com/me/api/pull/12
    ✅ merges when its checks pass
once it is merged, run git pull here: until then this folder has the old .fripouille.yml
```

- **It adopts what is on GitHub's default branch**, so merge your change there first.
  Your branches and files stay as they are.
- **It stops when your copy of the unit is not the same**, and names the files. Either
  you have an edit that is not merged, or your folder is behind and needs a
  `git pull`.
- **It asks once**, after showing what is new. `--yes` skips the question.
- **One pull request at a time.** While one from frip is open in the repository, it
  changes nothing and prints the address. Adopt several units together instead of
  one after the other.
- **It merges by itself** under the same rules as [an update](#pull-requests). It
  never waits for a Terraform plan, because it changes no settings.
- **If GitHub fails halfway**, the version is in the store already. Run the same
  command again: it adds no version, and opens the pull request.

### `frip provision`

```bash
cd ~/work/worker && frip provision      # the settings, on a new branch
frip provision --pr                     # in a pull request
frip provision --renew                  # new tokens, when the old ones end
```

It gives the repository you are in its [GitHub settings](#github-settings), which need more
than files: a workspace in HCP Terraform, and two variables and two secrets on GitHub. That
section says what it does, step by step. It lists everything first and asks once. What is
there already is left alone, so you can run it again at any time.

The files go on a new branch such as `frip/provision-2026-12-25-1`, or with `--pr` in a pull
request. That one always stays open, for you to read its Terraform plan. Once it is merged,
`frip update` keeps the files current.

Without a terminal it only prints the list, unless you pass `--yes`. The GitHub token is the
exception: only you can make it, so that step needs a terminal.

### `frip forget`

```bash
frip forget                # the repository you are in
frip forget docs           # another one, by its name in the hub
frip forget docs --pr      # delete the file in a pull request
frip forget docs --yes     # ask nothing; needed without a terminal
```

Deletes the repository's `.fripouille.yml`, which it leaves for you to commit, removes
its entry from the hub, and adds its folder to the `ignored` list. No other file
changes.

- **It asks once.** Any answer but yes changes nothing.
- **It refuses when `.fripouille.yml` has changes that are not committed**, or git does
  not have the file. Other uncommitted work does not matter.
- **If the folder is gone**, it only removes the entry from the hub.

With `--pr`, it deletes the file on GitHub's default branch instead, and your folder
stays as it is until your next `git pull`. This needs
[`gh`](https://cli.github.com), signed in.

- **The pull request merges by itself** under the same rules as
  [an update](#pull-requests).
- **If frip has another pull request open there**, it changes nothing and prints the
  address.
- **If GitHub refuses**, as it does for an archived repository, the hub stays as it was.
  Run it without `--pr`.

To take the repository back, bring `.fripouille.yml` back with git, if it is gone, and run
`frip discover` in the folder. Without the old file, frip offers to register the
repository as a new one.

### `frip doctor`

`frip doctor` shows where frip's files are and which strands it supports.
It writes nothing and runs before `frip init`:

```text
config:  none (defaults)
store:   ~/.local/share/fripouille
root:    ~/work
strands: agents, docs, github, make, tooling
```

It exits with a non-zero status when something is wrong, such as no store
yet (it then names the folder it looked in) or a config it cannot read.

### `frip version`

Prints the version of frip you are running.

## Files and settings

### The config

Optional. Settings live in `~/.config/fripouille/fripouille.yml` (or
`$XDG_CONFIG_HOME/fripouille/fripouille.yml`). Only `frip init` writes it, when
the store is not in its default place.

```yaml
store: ~/frip-store # the store, when not ~/.local/share/fripouille
root_subpath: main  # a folder with this name is a project (worktree layouts)
max_depth: 2        # levels to search below each folder under the root
```

With `root_subpath: main`, `~/work/project1/main/` is the project `project1`,
and sibling worktrees such as `~/work/project1/feature-x/` are left out.

`root` and `ignore` used to be config settings. frip stops with an error until
you remove them: `frip init` records the root in the hub, and ignored folders go
in the hub's `ignored` list.

### The hub

`hub.yml`, at the top of the store, is frip's own record: the root, the
repositories it knows, the pull requests they wait for, the ignored list and the versions. You can edit `root`
and `ignored` by hand, and a version's `from` after [a rename](#rename-a-repository):

```yaml
# ~/.local/share/fripouille/hub.yml
root: ~/work
ignored:
  - ~/work/archive
  - ~/work/clientA/*/old
  - /home/me/work/scratch   # added by "ignore"
```

Entries under `ignored` are absolute or `~/` paths and may use gitignore-style
wildcards. A matching folder is left out with everything under it, whichever
`--root` you use.

Commit your edits in the store: frip refuses to write to a store with
uncommitted changes. When frip next adds something it rewrites the file, sorted,
and comments are lost.

### The instance file

`.fripouille.yml`, at the top of a repository, is made by `frip discover` and
yours to edit and commit:

```yaml
components:
  tools:  {tags: [cli]}
  server: {tags: [django, htmx]}
  infra:  {} # nothing declared: frip goes by the files
synced:
  server:
    make/python: {version: 1, path: mk/python.mk}
not_needed:
  .: [github/settings]    # private: no rulesets on the free plan
  tools: [make/test]      # nothing to test
not_required: [site.yaml] # the weekly update's pull request starts no checks
```

- `components` declares the [tags](#tags) of each component. They replace the ones frip
  detects, also when the list is empty. Without `tags`, the detected ones count.
  A declared component that does not exist yet is reported by
  `frip discover` with `exists: false`.
- `synced` records which version of each unit a component has. frip writes it.
  Adding `mode: local` or `mode: seeded` to an entry makes `frip update` skip
  that unit. What else the two modes will do is [TBD]
  ([#17](https://github.com/gotofritz/fripouille/issues/17)).
- `not_needed` lists, by component, the units and the required targets
  (`make/help`, `make/lint`, `make/qa`, `make/test`, `make/install`) it does
  without on purpose, and under `.` the [documents](#documents), such as `docs/screenshot`. You write it, or untick the unit in
  [the list of `frip update`](#choosing-what-is-added). `frip status` then stops reporting them as missing,
  and `--verbose` lists them under `not_needed`. Delete the entry when you
  change your mind. If the component has one after all, `frip status` warns
  and reports it as usual.
- `not_required` lists the file names of workflows that `main` does not wait for on
  purpose, so that `frip status` does not name them. Only you write it.

### Shared includes

Targets that every repository should share live in include files, and the
`Makefile` keeps what is the repository's own:

```text
Makefile              settings, include lines, own targets
mk/common.mk          shared by every repository
mk/go.mk              shared by every Go repository
mk/go/                helper files of mk/go.mk
mk/release.mk         any other name: the repository's own
```

```make
BIN := tbuk

include mk/common.mk
include mk/go.mk

# adds to the shared qa
qa: eval-check

eval-check: ## Check the eval data
	./scripts/eval-check.sh
```

Settings go above the `include` lines, own targets below them. A line without
a recipe, such as `qa: eval-check`, adds to a shared target. A target with a
recipe replaces the shared one: make prints a warning and `frip status` lists
it as an override.

When you write a shared include:

- name no repository in it: what differs is a variable with a default
  (`CMD ?= ./cmd/$(BIN)`), or one that stops with `$(error ...)` when there is
  no good default
- keep to GNU make 3.81 and bash 3.2, the versions on macOS
- call helper scripts as `bash mk/go/x.sh`: frip does not record file modes
- put its `.PHONY` line in the include

[TBD] A repository whose one Makefile serves several components, in different
languages ([#22](https://github.com/gotofritz/fripouille/issues/22)).

### GitHub settings

A repository's settings on GitHub are Terraform in `infra/`, applied by a
workflow. The unit `github/settings` is the part that is the same everywhere:

```text
infra/
  main.tf                         the repository's own
  imports.tf                      the repository's own
  modules/repository/             shared: the house rules
  versions.tf                     shared
  .terraform.lock.hcl             shared
  .gitignore                      shared
  README.md                       shared: the setup, step by step
.github/workflows/terraform.yml   shared: plans a pull request, applies a merge
```

`main.tf` calls the module with the repository's name, description and required
checks, plus what only it needs: `is_template`, or a resource of its own, such as
Actions permissions. Any other `.tf` file is the repository's own too.

`main` also requires `Conventional Commit title` wherever
[`github/pr-title`](#shared-workflows) is there, and the last job of each
[shared CI](#the-ci-workflows), such as `Go checks`, with no line in `main.tf`. Adding
one of those workflows later runs Terraform, which then requires it.

- **The repository must be public.** GitHub's free plan has no rulesets for
  private ones, so the plan fails on them. List `github/settings` under
  `not_needed` there.
- **Visibility and GitHub Pages never change from here.** Set them on GitHub.
- **Merging an update changes live settings.** Read the plan on the pull request
  first. `frip update --pr` merges only when the plan shows no changes.
- When you edit the shared files, name no repository in them. After moving to a
  newer provider, run
  `terraform providers lock -platform=darwin_arm64 -platform=linux_amd64`.

To give a repository its settings, sign in once with `gh auth login` and
`terraform login`, and run [`frip provision`](#frip-provision) in the repository:

```text
$ cd ~/work/worker && frip provision
me/worker: this will
  create the HCP Terraform workspace worker-workspace in me
  set the variables TF_CLOUD_ORGANIZATION and TF_WORKSPACE
  create an HCP Terraform token and save it as the secret TF_API_TOKEN
  ask you for a GitHub token and save it as the secret TF_GITHUB_TOKEN
  add github/settings version 1 on a new branch
    with a first infra/imports.tf and infra/main.tf
Go ahead? [y/N]
```

- **One step is yours.** GitHub lets no program create a token, so frip opens its
  form, filled in. You choose the repository, generate the token, and paste it when
  `gh` asks. frip never sees it.
- **`main.tf` starts from what GitHub has now**, so the plan on the pull request
  shows only what the house rules change. If the settings are already in Terraform
  files of yours, frip prints `main.tf` and `imports.tf` for you to merge instead.
- **If `main` requires no checks yet**, `main.tf` starts with the jobs that run on every
  pull request. A comment names the ones it leaves out, such as those with a matrix.
- **If something fails**, run the command again. It does what is left.
- `--org` and `--workspace` choose other names in HCP Terraform. frip refuses a
  workspace that holds another repository's state.
- **Both tokens last 360 days**, just under the longest GitHub allows.
  `frip provision --renew` replaces them, and says where to delete the old ones.

Then push the branch and open a pull request, or let `--pr` do both. The merge applies
the settings, and
[`frip status`](#frip-status) says whether they work. `infra/README.md` has the
same setup step by step, to do or check by hand.

### Shared workflows

A workflow that does the same thing everywhere is a unit of its own, recorded under
component `.` like the settings:

| Unit | File | What it does |
|---|---|---|
| `github/pr-title` | `.github/workflows/pr-title.yml` | checks that a pull request's title is a [Conventional Commit](https://www.conventionalcommits.org) of at most 72 characters (any length from Dependabot), since a squash merge makes it the commit |
| `github/pr-template` | `.github/PULL_REQUEST_TEMPLATE.md` | not a workflow: the text a new pull request starts with |
| `github/ci-python` | `.github/workflows/ci-python.yml` | [runs `make qa`](#the-ci-workflows) in every folder with a `uv.lock`, and `make e2e` where there is one |
| `github/ci-go` | `.github/workflows/ci-go.yml` | the same with a `go.mod`, with the race detector and on the systems of the release |
| `github/ci-javascript` | `.github/workflows/ci-javascript.yml` | the same with a `pnpm-lock.yaml` |
| `github/ci-swift` | `.github/workflows/ci-swift.yml` | the same with a `Package.swift`, on macOS, and the package's tests on Linux |
| `github/audit-python` | `.github/workflows/audit-python.yml` | runs `make audit` in every folder with a `uv.lock` |
| `github/audit-go` | `.github/workflows/audit-go.yml` | runs `make audit` in every folder with a `go.mod` |
| `github/audit-javascript` | `.github/workflows/audit-javascript.yml` | runs `make audit` in every folder with a `pnpm-lock.yaml` |
| `github/release-go` | `.github/workflows/auto-release.yml` and `release.yml` | tags a version after `CI` passes on `main`, and publishes it with GoReleaser |
| `github/release-python` | `.github/workflows/release-python.yml` and `.github/scripts/release-python.sh` | [publishes](#other-releases) the version that a merged `make release` pull request carries |
| `github/release-swift` | `.github/workflows/release-swift.yml` and `.github/scripts/release-swift/` | [builds and publishes](#other-releases) a Mac app after a merge that releases |
| `github/release-extension` | `.github/workflows/release-extension.yml` and `.github/scripts/release-extension.sh` | [publishes](#other-releases) a browser extension's zips, and the add-on signed by Mozilla |
| `github/retry` | `.github/workflows/retry.yml` and `.github/scripts/retry-without-runner.sh` | [runs jobs again](#jobs-without-a-runner) that GitHub had no runner for |

`pr-title` and `pr-template` are for every repository, and `retry` for one with a job on macOS. The others
are only for one with a component in the language, in any folder: `audit-javascript` and `ci-javascript` for
JavaScript and TypeScript. `release-swift` is only for one whose Swift component is an
`app`, and `release-extension` for one with a `browser-extension`.

To share one, merge it in the repository where it is right, and adopt it there:

```bash
cd ~/work/api && frip adopt github pr-title --pr
```

Then open the pull requests, in the root, for the repositories that lack it and those that
have an older version:

```bash
frip update github pr-title --pr
```

- **A repository's own copy is replaced.** When the file is there and not recorded,
  `frip update` puts the shared one in its place. It names the file first, and the
  pull request stays open for you.
- **To keep your own, or do without**, untick it
  [in the list](#choosing-what-is-added), or write the unit under `not_needed` in
  [the instance file](#the-instance-file) yourself.
- **A unit is the whole file.** Put a repository's own jobs in a workflow of their own,
  and name no repository in a shared one.
- **`main` waits for the title check and the shared CI by itself**, with
  [the settings](#github-settings). For another one, add its name to `required_checks`
  in `infra/main.tf`, after the workflow is on `main`: a check that never runs blocks
  every pull request.
- If GitHub refuses the push of a workflow over HTTPS, run
  `gh auth refresh -s workflow`.

- **On a Mac, two names that differ only in case are one file.** Delete a
  `pull_request_template.md` in lower case before you bring in `pr-template`.

#### The CI workflows

Each is called `CI`, sets up the tools and runs what `make qa` runs on your machine, in
every folder with a project of its language. It fails when `make qa` changes a file. Its
last job, `Python checks`, `Go checks`, `JavaScript checks` or `Swift checks`, is the one
`main` waits for. A repository with two languages has both, and its releases wait for both.

What a repository adds, all of it optional:

| To | Do this |
|---|---|
| check something else | make `qa` depend on a target of your own, such as `qa: scenarios` |
| install a program the checks need | write `.github/scripts/ci-setup.sh`. It runs before `make qa`, on Linux, and on macOS for Swift |
| skip the checks when nothing they read changed | write `.github/scripts/code-changed.sh`. It gets the base commit and the language (`python`, `go`, `javascript` or `swift`), and prints `code=true` or `code=false`. Only pull requests ask it |
| run browser tests in Python | add a target `e2e` that passes `$(ARGS)` to pytest, with `pytest-playwright` |

- **Go is tested on the systems it is released for**: `goos` in the GoReleaser
  configuration, or Linux only without one. Windows is tested on every pull request,
  macOS after the merge only, since GitHub is often short of those runners. A failure
  there still stops the release.
- **OpenSpec's command** is installed when there is a folder `openspec/`.
- **Take the place of an older CI in two pull requests.** `main` waits for the old
  checks until the settings change, so first add the shared workflow and take the old
  names out of `required_checks`, and delete the old workflow in the next one.
  The shared settings have to be up to date before that.

#### A coverage badge

The badge needs no workflow. [shields.io](https://shields.io/badges/dynamic-regex-badge)
reads `COVERAGE_MIN` from the `Makefile` on `main`, and shows `coverage ≥ 95%`. CI fails
below that number, so the badge is true while `main` is green. In the README, with your own
name and repository in place of `me` and `api`:

```markdown
![Coverage](https://img.shields.io/badge/dynamic/regex?url=https%3A%2F%2Fraw.githubusercontent.com%2Fme%2Fapi%2Fmain%2FMakefile&search=COVERAGE_MIN%20%3A%3D%20(%5Cd%2B)&replace=%E2%89%A5%20%241%25&label=coverage&color=brightgreen)
```

- The `Makefile` needs a line `COVERAGE_MIN := 95` of its own: shields.io does not see
  the default in `mk/`.
- For a project in a folder, write `main%2Ftools%2FMakefile`.
- The repository must be public.

#### The audits

An audit looks up the packages a project locks in the lists of known
vulnerabilities, on every pull request, on `main` and every Monday. The workflow
only finds the projects. What it runs in each is `make audit`, from the shared
include of the language, so you get the same answer on your machine:

| Include | Check | Fails for |
|---|---|---|
| `make/python` | `Python audit` | any known vulnerability |
| `make/go` | `Vulnerability scan` | one in a dependency, in code the project calls. One in Go's standard library is a warning |
| `make/typescript` | `JavaScript audit` | a high or critical one, development packages included. The others are counted. `AUDIT_LEVEL` in the `Makefile` changes the level |

- **Bring the include first.** Without a `make audit`, the check fails.
- **Nothing to audit is a failure too**: no project in the language, or a lockfile
  the tool cannot read. A repository whose project has no lockfile lists the unit
  under `not_needed`.
- **An older audit stays.** `frip update` replaces only the files of the unit, so
  delete a workflow or a job of your own that does the same.
- The Go and TypeScript ones need `jq`.

#### Releases of Go projects

`release-go` expects two things of the repository: a workflow called `CI` that runs
on `main`, such as `github/ci-go`, and a `.goreleaser.yaml`. After `CI` passes, the commits since the last tag
decide the next version. Every merge can then make a release, so list the unit
under `not_needed` where you release by hand.

#### Other releases

The workflow is called `Release` in each, and leaves the repository's own files to it.

| Unit | When it publishes | What the repository has |
|---|---|---|
| `release-python` | `CI` has passed on `main` for a version without a release | a workflow called `CI`, `[tool.commitizen]` in `pyproject.toml`, and `make release` from `make/python` |
| `release-swift` | a merge with a `feat`, `fix`, `perf` or breaking commit | `make/swift`, whose `make dist` makes the zip, and the major version of Xcode in `.xcode-version` |
| `release-extension` | `CI` has passed on `main` for a version without a release | a workflow called `CI`, `.cz.toml` and `CHANGELOG.md` beside `package.json`, `web-ext` in it, a `make zip`, and `make release` from `make/typescript` |

- **`release-python` and `release-extension` do nothing until you run `make release`**,
  so every such repository can have them. `make release` makes a branch with the new version and
  its section of `CHANGELOG.md`: push it, and merge its pull request. It works in
  each folder that has both files, and takes the tag from commitizen's
  `tag_format`. For another prefix than `v`, set `RELEASE_PREFIX` in the `Makefile`
  as well. For an extension it needs [uv](https://docs.astral.sh/uv/).
- **A repository with two parts** releases each from its own folder, with a tag format
  of its own, such as `server-v$version` and `ext-v$version`. An extension in a folder is
  not marked as the repository's latest release. Name the format you had before in
  `legacy_tag_formats`, or the version of today is published again.
- **Installed copies of an extension** hear of a new version when the manifest's
  `update_url` is `https://raw.githubusercontent.com/me/api/ext-updates/updates.json`:
  the workflow writes that file, on the branch the address names. Any other address is
  left to you.
- **Signing an extension** needs the secrets `AMO_API_KEY` and `AMO_API_SECRET` in
  the GitHub environment `store-publishing`. Add yourself there as a required
  reviewer, and GitHub asks you before each. Without the secrets a release has only
  the zips, and its run shows a warning. frip does not check them.
- **An older release workflow stays.** `frip update` replaces only the files of the
  unit, so delete your own `release.yml` or release job.

#### Jobs without a runner

GitHub cancels a job that has waited 15 minutes for a runner, which happens often
for macOS, and the run then counts as failed. `retry` runs the failed jobs of that
run again, up to three times. It leaves alone a run where a check really failed, one
you stopped yourself, and one that a newer run of the branch replaced.

- **It looks after the workflows called `CI` and `Release`.** A job on macOS in a
  workflow with another name is not run again.
- **frip looks at your workflows to see who needs it**: a job on macOS is one whose
  `runs-on`, or the matrix it comes from, has a name that starts with `macos-` or
  `xcode-`. It does not see a name that comes from a variable.
- **It works from the default branch**, so it starts to help once it is merged.

### Agent setup

What you want your coding agents to do in every repository is shared in layers, and
`AGENTS.md` keeps what is about the repository itself:

```text
AGENTS.md                      imports, then the repository's purpose and architecture
CLAUDE.md                      one line, @AGENTS.md
.agents/rules/common.md        rules for every repository
.agents/rules/go.md            rules for every Go repository
.agents/rules/cli.md           rules for every command-line tool
.agents/skills/tdd/            a skill
.claude/skills/tdd             a link to it, where Claude Code looks
.claude/hooks/check-tdd.sh     a hook
.claude/settings.json          the repository's own: which hooks run, and permissions
```

| Unit | What it has | For |
|---|---|---|
| `agents/common` | a rule: decisions, commits, branches, pull requests. Hooks that refuse a `claude/…` branch, and remind at an edit to a shared file | every repository |
| `agents/tdd` | a rule, the `tdd` skill, a hook that refuses code no test covers | every repository |
| `agents/openspec` | a rule: the change cycle. The `openspec` skills | every repository |
| `agents/troglodyte`, `agents/ponytail` | the skills, and hooks that switch them on in each session | every repository |
| `agents/deai` | the skill | every repository |
| `agents/share-improvement` | the skill that [shares a lesson](#improve-something-once-and-copy-it-everywhere) with the other repositories | every repository |
| `agents/go`, `agents/python`, `agents/rust`, `agents/swift`, `agents/typescript` | a rule: tools, code, how tests are organised | one with a component in the language |
| `agents/cli` | a rule for command-line tools | one with a component tagged `cli` |
| `agents/django` | a rule for Django apps: views, APIs, data | one with a component tagged `django` |
| `agents/fastapi` | a rule for what FastAPI adds to Starlette | one with a component tagged `fastapi` |
| `agents/starlette` | a rule for Starlette apps: routes, data, access, tests | one with a component tagged `starlette` |
| `agents/htmx` | a rule for pages made on the server: fragments, templates, assets | one with a component tagged `htmx` |
| `agents/browser-extension` | a rule for browser extensions: layers, permissions, privacy | one with a component tagged `browser-extension` |

`AGENTS.md` starts with an import for each rule:

```markdown
@.agents/rules/common.md
@.agents/rules/tdd.md
@.agents/rules/go.md
```

- **The repository's own text wins** where it differs from a shared rule.
- **`frip update` adds the import of each rule it adds**, below the imports that are there,
  and changes no other line. When nothing else is left for you, the pull request merges by
  itself. Look later whether your own text now repeats the rule. An `AGENTS.md` that
  imports no shared rule yet, or that is a link, is left to you: frip gives you the lines.
- **frip never edits a `CLAUDE.md` or a `.claude/settings.json` that is there.**
  `frip update` writes the first ones, and otherwise gives you what to add.
- **`frip status` names the imports and hooks that are missing**, also those of older rules,
  which `frip update` does not add. It does not read what else the files say.
- **To do without a unit**, write it under `not_needed` in
  [the instance file](#the-instance-file).
- **Declare the [tags](#tags)** that frip does not detect: a Python tool without
  `tags: [cli]` is not offered `agents/cli`.
- **Agents don't need frip, or its repository.** `common.md` tells them which files are
  shared, how to add to the shared make targets, and what to do when a shared file
  should change.
- **A hook reminds the agent when it edits a shared file** with Claude Code's `Write` or
  `Edit` tool. The edit goes through. The reminder says where the repository's own changes
  go, and to undo the edit if you did not agree to it. The hook looks at `synced` in
  `.fripouille.yml`, and does not see edits made by shell commands. `frip status` reports
  every changed shared file as `modified`.
- **Your own skills are left alone.** A skill with another name, in `.agents/skills/` or
  `.claude/skills/`, is in no unit.
- **Claude Code reads the imports.** Another agent may only see their names, so say above
  them that these files are to be read first, as the `AGENTS.md` that frip writes does.
- **`troglodyte` keeps an agent's answers short.** It is on in each session.
  `/troglodyte ultra` makes them shorter still, `/troglodyte off` stops it, and
  `/troglodyte status` says which is on. It is adapted from caveman, and replaces it.
- **The `openspec` skills come from OpenSpec.** For a new version, run `openspec update`
  in one repository, adopt it there, and update the others.
- **On Windows**, git writes links as plain files unless `core.symlinks` is on, which
  needs the developer mode of Windows.

A repository can hold a rule only to share it, such as `python.md` in one written in
Go: frip does not ask it to import that.

When you write a shared rule or hook, name no repository in it, and keep hooks to bash
3.2, the version on macOS.

#### A status line

A status line is a matter of taste, so it is in no unit. Keep it in your home folder, in
`~/.claude/settings.json`:

```json
{ "statusLine": { "type": "command", "command": "bash ~/.claude/statusline.sh" } }
```

The hooks of `troglodyte` and `ponytail` write the level that is on to
`~/.claude/.troglodyte-active` and `~/.claude/.ponytail-active`. This
`~/.claude/statusline.sh` shows both, as in `[TROGLODYTE:FULL] [PONYTAIL:FULL]`:

```bash
for mode in troglodyte ponytail; do
  flag="$HOME/.claude/.$mode-active"
  [ -f "$flag" ] && [ ! -L "$flag" ] || continue
  level=$(head -c 64 "$flag" | tr -cd 'a-z-')
  printf '[%s] ' "$(printf '%s:%s' "$mode" "$level" | tr '[:lower:]' '[:upper:]')"
done
```

A `statusLine` in a repository's `.claude/settings.json` replaces yours, so take it out
there.

### Tool settings

The rules of a linter are written once, and what a repository does differently stays
in the repository:

| Unit | File | For | The repository's own |
|---|---|---|---|
| `tooling/ruff` | `ruff.shared.toml` | a component in Python | `.ruff.toml` or `ruff.toml`, which extends it |
| `tooling/golangci-lint` | `.golangci.yml` | a component in Go | `//nolint` in the code, with a reason |
| `tooling/swiftlint` | `swiftlint.shared.yml`, `Tests/.swiftlint.yml` | a component in Swift | `.swiftlint.yml`, which names it as its parent |
| `tooling/swift-format` | `.swift-format` | a component in Swift | nothing: it is the same everywhere |
| `tooling/typescript` | `tsconfig.shared.json` | a component in TypeScript | `tsconfig.json`, which extends it |
| `tooling/eslint` | `eslint.shared.js` | a component in TypeScript | `eslint.config.js`, which imports it |
| `tooling/browser-extension` | `eslint.extension.js`, `vitest.extension.js` with its types, `svelte.config.js`, `.prettierrc.json`, and two files in `tests/setup/` | a browser extension | `eslint.config.js` and `vitest.config.ts`, which import them |
| `tooling/gitignore` | a block in `.gitignore` | every repository | the other lines of the file |
| `tooling/pre-commit` | a block in `.pre-commit-config.yaml` | every repository | the other lines of the file |
| `tooling/dependabot` | a block in `.github/dependabot.yml`, which [frip works out](#dependabot) | every repository with something to update | the other entries of the file |

When it adds a unit and a file of your own is missing, `frip update` writes a first one that uses the
shared files. One that is there it leaves alone, and says what to add.

**ruff** reads one file, which can start from another:

```toml
extend = "ruff.shared.toml"

[lint]
extend-select = ["T20"]     # adds to the shared rules
ignore = ["D107"]           # adds to the shared exceptions

[lint.extend-per-file-ignores]
"src/tools/cli.py" = ["T201"]
```

- **Use `extend-select`, not `select`.** `select` replaces the shared list, and frip does not
  notice.
- **The two files lie side by side.** ruff reads the patterns of a shared file, such as
  `tests/**`, from that file's folder.
- **ruff ignores `[tool.ruff]` in `pyproject.toml` once there is a `.ruff.toml`.** So
  `frip update` writes a first `.ruff.toml` only when there is no such table.
- **The shared file has the rules for every framework**, such as Django's. In a repository
  that does not use it they find nothing.
- **It leaves out `target-version`**: ruff takes it from `requires-python`.

**pytest, coverage and ty** are not shared: most of their settings are about one project.
`frip update` only gives a Python component a first version, together with
`tooling/ruff`, and never looks at it again:

| File | First version | Needs |
|---|---|---|
| `pytest.toml` | tests in `tests/`, and pytest's strict mode | pytest 9.0 |
| `.coveragerc.toml` | branches count, and `if TYPE_CHECKING:` does not | coverage 7.13 |
| `ty.toml` | checks `src/` and `tests/`: change it if your code is elsewhere | |

A tool that has settings already, in `pyproject.toml` or in another file, gets none: the
tools ignore `pyproject.toml` once there is a file of their own, and coverage does not
say so. To move them there by hand:

- `[tool.pytest.ini_options]` becomes `[pytest]` in `pytest.toml`. There, `addopts` is a list.
- `[tool.coverage.run]` becomes `[run]` in `.coveragerc.toml`, and `[tool.coverage.report]`
  becomes `[report]`.
- `[tool.ty.src]` becomes `[src]` in `ty.toml`.

**golangci-lint** cannot start from another file, so `.golangci.yml` is the same everywhere.

**SwiftLint** adds your lists to those of the shared file:

```yaml
parent_config: swiftlint.shared.yml
included: [Sources, Tests, App]
```

Run it without `--config`, or it skips `Tests/.swiftlint.yml`.

**TypeScript** takes several files in `extends`, and the last one wins:

```json
{ "extends": ["./.wxt/tsconfig.json", "./tsconfig.shared.json"] }
```

**ESLint and Vitest** settings are JavaScript, and import the shared ones. This is an
extension's `eslint.config.js`:

```js
import { domain, extension } from "./eslint.extension.js";
import { first, last } from "./eslint.shared.js";

export default [...first, ...extension, domain(["src/core/**/*.ts"]), ...last];
```

- **Your own rules go before `...last`**, which turns off what Prettier decides.
- **`domain` takes the folders that must not know the browser or Svelte.** The rule is
  shared, the folders are yours.
- **The shared files need packages, and `"type": "module"`.** frip installs nothing: `frip
  setup tooling` and `frip status` name what `package.json` lacks.

**`.gitignore` and pre-commit** settings are one file each, at the top of the repository,
and neither can start from another. So only a block in it is shared:

```gitignore
# frip:begin tooling/gitignore
.DS_Store
.env
# frip:end tooling/gitignore

# this repository's own
output/
```

- **The lines between the markers are frip's, and all others are yours.** `frip update` changes
  the block only, and `frip adopt` takes the block only. An edit inside it makes the unit
  `modified`, and so does `pre-commit autoupdate`.
- **`frip update` puts the block in**, at the top of `.gitignore` and first under
  `repos:`, or makes the file. It changes none of your lines, and names those that the block
  repeats: take them out on the branch.
- **Your lines win.** `!.env` below the block makes git see `.env` again. To keep hooks off a
  file, use `exclude:` at the top of the pre-commit settings: it holds for every hook.
- **Both belong to the whole repository** and are recorded under component `.`. For one that
  should do without pre-commit, put `tooling/pre-commit` under `not_needed`.
- **Keep the markers in pairs.** When one is missing or a block is there twice, `frip status`
  has an issue, and frip leaves the file alone.
- **The `.gitignore` block is the same for every language**: a pattern for another one matches
  nothing. It has only names that no project uses for its own files, so not `build/` or `dist/`.

#### Dependabot

Dependabot opens pull requests for new versions of what a repository uses. Which entries
`.github/dependabot.yml` needs depends on what is in the repository, so there is no shared
version of it: frip looks at the files and writes a block for them.

```yaml
version: 2
updates:
  # frip:begin tooling/dependabot
  - package-ecosystem: uv
    directory: /tools
    schedule:
      interval: weekly
    commit-message:
      prefix: chore
      include: scope
    groups:
      uv-minor-patch:
        update-types: [minor, patch]
  # frip:end tooling/dependabot
```

| Entry | When there is |
|---|---|
| `gomod`, `uv`, `npm`, `swift`, `cargo` | a component whose folder has `go.mod`, `uv.lock`, `package.json`, `Package.swift` or `Cargo.toml`: one entry for each |
| `github-actions` | a workflow |
| `pre-commit` | a repository of hooks in `.pre-commit-config.yaml` |
| `terraform` | `github/settings`, in the repository where it started |

- **What came from another repository is left out.** A shared workflow gets its new versions
  where it started, and reaches the others with `frip update`. So the block has the workflows
  a repository received under `exclude-paths`, and the hooks of the shared block under `ignore`.
  An entry with nothing left to update is not there at all. A unit started in the repository that its
  version 1 came from.
- **It is not recorded in `.fripouille.yml`, and has no versions.** `frip status` says it is `behind`
  when frip would write something else, such as after a new component. `frip update` writes it
  again.
- **Limited to a strand or a unit**, such as `frip update github`, it writes a block that is
  there again only when it changes other files. `frip provision` does that too.
- **Your own entries win.** For other settings, such as another prefix, write the entry outside the
  block, with the same `package-ecosystem` and `directory`. The next `frip update` takes frip's
  out, because Dependabot refuses two for the same folder. An own entry with `directories`
  stands for all folders of its ecosystem.
- **`frip update` changes no entry that is there.** When it adds the block, it names those that
  frip would write itself. Delete the ones that do not need to be different, and run
  `frip update`.
  When the file has an entry for everything already, there is no block: delete
  one first, then run `frip update`.
- **A file called `dependabot.yaml` is left alone.** Rename it to `.yml` to have the block.
- **To do without it**, put `tooling/dependabot` under `not_needed`.

When you write shared settings, name no repository or path of one. If a hook formats
such files, run it on them before you adopt: a file that a hook changes is `modified`
from then on.

[TBD] Rust
([#47](https://github.com/gotofritz/fripouille/issues/47)).

### Documents

What people need to use a repository, or to send a change to it. Two files are shared:

| Unit | File | For |
|---|---|---|
| `docs/contributing` | `CONTRIBUTING.md`: start with the problem, and what a pull request needs | every repository |
| `docs/license` | `LICENSE` | a repository with no licence file, whatever its name |

frip never replaces a licence, because that changes the terms others got the code under. To
choose another one, add it before you run `frip update`.

The others are each repository's own:

| Key | What | For |
|---|---|---|
| `docs/readme` | `README.md` | every repository |
| `docs/user-guide` | `docs/user-guide.md` | one with code |
| `docs/developer-guide` | `docs/developer-guide.md` | one with code |
| `docs/screenshot` | an image in `README.md` that is a file of the repository; a badge does not count | one with code |
| `docs/changelog` | a link in `README.md` to a `CHANGELOG.md`, or to the releases page on GitHub | one with code |

A repository has code when it has a component in a language other than Terraform.

- **The README is short**: one paragraph on what the app does, a screenshot, and links to
  `CONTRIBUTING.md`, the licence, the guides and the changelog. frip checks the links and the
  image, not the text.
- **`frip update` starts** the README and the guides that are not there. Each has the line
  `<!-- frip: still to be written. … -->`: delete it once you have written the document. Until
  then `frip status` names it. A README that is there stays as it is, and frip prints the
  links to add.
- **To do without one**, such as a screenshot of a library, put its key under `not_needed`:

  ```yaml
  not_needed:
    .: [docs/screenshot]
  ```

## Glossary

The words frip uses, such as instance, component, strand and unit, are defined
in the [glossary](glossary.md).
