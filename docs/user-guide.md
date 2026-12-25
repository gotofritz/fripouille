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
  - [Bring a repository onto the shared includes](#bring-a-repository-onto-the-shared-includes)
  - [Improve something once and copy it everywhere](#improve-something-once-and-copy-it-everywhere)
  - [Resolve an update conflict](#resolve-an-update-conflict)
  - [Seed a new repository](#seed-a-new-repository)
  - [Ask questions with yq](#ask-questions-with-yq)
  - [Leave a repository out](#leave-a-repository-out)
  - [Back up the store, or use it on another machine](#back-up-the-store-or-use-it-on-another-machine)
- [Commands](#commands)
  - [frip init](#frip-init)
  - [frip discover](#frip-discover)
  - [frip status](#frip-status)
  - [frip adopt](#frip-adopt)
  - [frip update](#frip-update)
  - [frip doctor](#frip-doctor)
  - [frip version](#frip-version)
- [Files and settings](#files-and-settings)
  - [The config](#the-config)
  - [The hub](#the-hub)
  - [The instance file](#the-instance-file)
  - [Shared includes](#shared-includes)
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

What frip can compare and copy is called a **strand**. There is one today,
**make**: your Makefiles. Terraform, GitHub workflows and agent instructions
are planned [TBD].

Three things to know before you start:

- **frip does not touch your work in progress.** Updates go to a new branch for
  you to review. Your checked-out branch, index and files stay as they are.
- **frip never pushes, and never uses the network.** You push and open the pull
  requests.
- **frip never runs anything from your repositories.** It reads files and calls
  `git`.

### What frip expects

frip makes a few assumptions about how you work:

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
    frip -- "update: new branch" --> worker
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
  `mk/go.mk`, together with its helper files in `mk/go/`.

The [glossary](#glossary) has every term.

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
    frip-->>You: worker: include go is behind (synced 1, latest 2)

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

3. **Review and commit each `.fripouille.yml`.** frip lists the repositories
   where it made one. Correct any function it got wrong, or could not work out:

   ```bash
   frip status | yq '.by_instance | with_entries(select([.value.components[].function] | contains(["unknown"]))) | keys'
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
     - 'make .: missing includes common, go'
     - 'make .: missing targets help, install, lint, qa'
   ```

[TBD] An agent skill that moves a repository over for you
([#21](https://github.com/gotofritz/fripouille/issues/21)).

### Bring a repository onto the shared includes

`frip update` only updates units a repository already has, so the first copy is
made by hand. [TBD] frip will offer to add missing units itself
([#16](https://github.com/gotofritz/fripouille/issues/16)).

1. **Find the latest version** of each unit, then copy it from the store. With
   the default store, and version 2 of `make/go` and 1 of `make/common`:

   ```bash
   ls ~/.local/share/fripouille/units/make/go    # 1 2

   cd ~/work/worker
   mkdir -p mk
   cp -R ~/.local/share/fripouille/units/make/common/1/. mk/
   cp -R ~/.local/share/fripouille/units/make/go/2/. mk/
   ```

2. **Trim the Makefile.** Add the settings and `include` lines, and delete the
   targets that now come from the includes. Keep the ones that are the
   repository's own:

   ```make
   BIN := worker

   include mk/common.mk
   include mk/go.mk
   ```

3. **Check that it works**, for example with `make help` and `make qa`. If you
   renamed or dropped a target, look for its old name in CI and the docs.

4. **Commit, then record the versions.** The files match the latest version, so
   `adopt` makes no new one: it only notes in `.fripouille.yml` which version
   the repository has.

   ```bash
   git add Makefile mk
   git commit -m "build: use the shared makefiles"
   frip adopt make common
   frip adopt make go
   git add .fripouille.yml
   git commit -m "chore: track the shared makefiles with frip"
   ```

If the repository already has a `mk/go.mk` that differs from the store's, `adopt`
refuses and says to update first. Copy the latest version over it as in step 1,
and redo your changes on top once the version is recorded.

### Improve something once and copy it everywhere

Say you improve the `lint` target in `api`, and want it in every Go repository.

1. **Make the change in the shared include**, `mk/go.mk`, not in the `Makefile`.
   Test it there, and commit it.

2. **Adopt it** as the next version:

   ```text
   $ cd ~/work/api
   $ frip adopt make go
   adopted make/go from api/. as version 2
   .fripouille.yml updated, uncommitted: review and commit it
   ```

   If frip says to update first, `api` did not have the latest version. Run
   `frip update` there, merge the branch, and adopt again.

3. **See who is behind:**

   ```bash
   cd ~/work
   frip status | yq '.by_instance | with_entries(select(.value.issues)) | map_values(.issues)'
   ```

   ```yaml
   worker:
     - 'make .: include go is behind (synced 1, latest 2)'
   ```

   A repository that has edits of its own shows as `modified` instead of
   `behind`. `frip update` covers it all the same.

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

5. **Push each branch and open a pull request.** frip does not push:

   ```bash
   cd ~/work/worker
   git push -u origin frip/update-2026-12-25-1
   ```

   [TBD] frip will be able to open the pull requests
   ([#15](https://github.com/gotofritz/fripouille/issues/15)).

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

### Seed a new repository

[TBD] There is no command that creates a repository from templates yet
([#17](https://github.com/gotofritz/fripouille/issues/17)). For now:

1. Create the repository with its manifest (`go.mod`, `package.json`, ...) and
   make a first commit.
2. Run `frip discover` and answer `c` to register it. Check the function in
   `.fripouille.yml`, and commit the file.
3. Follow [Bring a repository onto the shared includes](#bring-a-repository-onto-the-shared-includes).
   With no old targets to move, it is only the copy, a short `Makefile` and
   `frip adopt`.

From then on `frip update` keeps it current, like the others.

### Ask questions with yq

`frip status` tells you about every repository at once. Pipe it to
[yq](#install-yq) to ask one thing.

**Which repositories does frip know?**

```bash
frip status | yq '.by_instance | keys'
```

**Which have a component whose function is unknown?** Declare it in their
`.fripouille.yml`.

```bash
frip status | yq '.by_instance | with_entries(select([.value.components[].function] | contains(["unknown"]))) | keys'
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

**Which version of each shared include does everyone have?** Versions are in the
full report, so this one needs `--verbose`.

```bash
frip status --verbose | yq '.by_instance | map_values(.strands.make.components[].includes | map_values(.version))'
```

Run these from the root. Inside a repository, `frip status` covers only that
one. If you prefer `jq`, add `--format json`.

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
| [`frip discover`](#frip-discover) | find repositories and register new ones | the hub, and new `.fripouille.yml` files you agree to |
| [`frip status`](#frip-status) | show how the repositories compare | nothing |
| [`frip adopt`](#frip-adopt) | make a repository's unit the next version | the store, the repository's `.fripouille.yml` |
| [`frip update`](#frip-update) | bring repositories to the latest versions | a new branch in each repository |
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
removed.

#### Components

Each project is split into **components**: folders holding a manifest
(`go.mod`, `package.json`, `pyproject.toml`, `Package.swift`, `Cargo.toml`, a
Lean lakefile, an Xcode project, Terraform files), the project root included.
For each one the report gives its languages, tools (package managers, make,
docker), function and the files that gave them away:

```yaml
by_project:
  yarkie:
    components:
      tools:
        exists: true
        languages: [python]
        tools: [uv]
        function: cli               # declared in .fripouille.yml
        function_detected: unknown
        function_declared: cli
        evidence: [tools/pyproject.toml, tools/uv.lock]
      ui:
        exists: true
        languages: [typescript]
        tools: [pnpm]
        function: spa               # vite.config.ts
        function_detected: spa
        function_declared: ""
        evidence: [ui/package.json, ui/pnpm-lock.yaml, ui/tsconfig.json, ui/vite.config.ts]
```

Detection uses file names only, and only the files git reports (so
`.gitignore` applies). Functions are `cli`, `rest-server`, `spa`,
`browser-extension`, `app`, `library`, `github-settings` or `unknown`. A
repository can declare its own in [`.fripouille.yml`](#the-instance-file).

With yq, for example to list the new projects:

```bash
frip discover | yq '.by_project | with_entries(select(.value.status == "new")) | keys'
```

### `frip status`

`frip status` looks at the instances under the root (repositories with a
`.fripouille.yml`, or only the current one when run inside it). It never
shows file content and never writes anything.

```bash
frip status                    # the summary, YAML on stdout
frip status --verbose          # every file and target, with dates and fingerprints
frip status --make --format json
```

By default it prints a summary: each instance's path, GitHub repository and
components (languages, function and the strands they have files in), with
an `issues` list of what needs attention: missing required targets,
missing shared includes, and shared includes that are behind, modified or
unsynced. `new` lists repositories under the root with no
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
the same languages and function (for example `go/cli` or
`typescript/browser-extension`) are compared: each file path and required
target lists its variants, most shared first, with the components that
have each one.

A component's **shared includes** are listed under `includes`, each with its
unit (`make/go`) and a `version` state: `current`, `behind` (an older
version, unchanged), `modified` (changed since the version it has, whether or
not there is a newer one),
`unsynced` (the unit has versions but this component has none recorded) or
`untracked` (no versions yet). Their targets have the kind `shared`. A target
the repository also defines itself is listed under `overrides`. Shared
includes a component should have and does not are under `missing_includes`,
once the store has a version of them.

The summary is made to be piped to `yq`: see
[Ask questions with yq](#ask-questions-with-yq).

[TBD] A to-do view, and a `frip check` for CI
([#20](https://github.com/gotofritz/fripouille/issues/20)).

### `frip adopt`

`frip adopt <strand> <name>` makes a repository's committed unit the next
canonical version of it:

```bash
cd ~/work/api && frip adopt make go            # mk/go.mk of the component you are in
frip adopt make typescript --component ui      # another component
```

The include and its helper files, as committed (commit your edits first), are
saved in the store in `units/make/go/<N>/` and committed there, and the
repository's `.fripouille.yml` records the version under `synced` (left for
you to commit). Versions are linear: adopt is refused unless the component has
the latest version, so you update first. An include that already matches the
latest version is recorded, not added again. A single target cannot be
adopted: move it into an include.

### `frip update`

`frip update` brings repositories to the store's latest unit versions:

```bash
cd ~/work/api && frip update     # this instance only (or --here)
cd ~/work && frip update         # every instance under the root (or --all)
frip update --yes                # create the branches without asking
```

For each component's `managed` unit that is behind, frip merges every file
of the unit (`mk/go.mk` and `mk/go/...`) from the version you have to the
latest one, over your committed files, so your own edits survive. Helper
files the new version adds or removes are added or removed; your Makefile,
other `.mk` files and helper files no version has are left alone. A unit
applies whole or not at all: a conflict is reported, with its lines, and
that unit stays at its version. `seeded` and `local` units are skipped.

The result, with the bumped `synced` versions in `.fripouille.yml`, is one
commit on a new branch `frip/update-<date>-<n>` from your head commit, made
by `frip`. Your checked-out branch, index and files are not touched,
uncommitted edits are left as they are (the plan names the files that have
them), and nothing is pushed. With `root_subpath`, a worktree for the branch
is added next to the instance folder (`p/frip-update-...` beside `p/main`).

On a terminal frip shows each instance's diff and asks before creating its
branch. Without one to ask on (a script, or standard input or standard error
redirected), it prints the plan only, unless you pass `--yes`.

See [Resolve an update conflict](#resolve-an-update-conflict) for what to do
about a conflict.

### `frip doctor`

`frip doctor` shows where frip's files are and which strands it supports.
It writes nothing and runs before `frip init`:

```text
config:  none (defaults)
store:   ~/.local/share/fripouille
root:    ~/work
strands: make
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
repositories it knows, the ignored list and the versions. You can edit `root`
and `ignored` by hand:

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
  tools:  {function: cli}
  server: {function: rest-server}
synced:
  server:
    make/python: {version: 1, path: mk/python.mk}
```

- `components` declares what each component is for: `cli`, `rest-server`, `spa`,
  `browser-extension`, `app`, `library`, `github-settings` or `unknown`. A
  declaration wins over what frip detects, except `unknown`, which means "not
  decided". A declared component that does not exist yet is reported by
  `frip discover` with `exists: false`.
- `synced` records which version of each unit a component has. frip writes it.
  Adding `mode: local` or `mode: seeded` to an entry makes `frip update` skip
  that unit. What else the two modes will do is [TBD]
  ([#17](https://github.com/gotofritz/fripouille/issues/17)).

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

## Glossary

The words frip, its specs and its code use, with one meaning each. The specs
(`openspec/specs/`) are the authority on behaviour; this section only fixes the
vocabulary.

### Places

| Term | Meaning |
|---|---|
| **root** | the folder frip looks under for projects: `--root`, else the hub's `root` (set by `frip init`), else the current folder |
| **config** | `~/.config/fripouille/fripouille.yml` (or under `$XDG_CONFIG_HOME`): optional settings the user writes by hand (`store`, `root_subpath`, `max_depth`). Only `frip init` writes it, when the store is moved |
| **hub** | frip's own record, `hub.yml` at the top of the store: the `root`, the instances it knows, the `ignored` list and the unit versions. Committed by frip, editable by hand (commit your edits) |
| **store** | the git repository frip owns, `~/.local/share/fripouille` by default, holding the hub and every unit version's content. Created by `frip init` |
| **ignored list** | the hub's `ignored`: absolute or `~/` paths, with wildcards, that frip leaves out wherever they appear. The only ignore list |

### Repositories

| Term | Meaning |
|---|---|
| **project** | a folder discover finds under the root: one holding `.git`, or one named `root_subpath`. Named by its path relative to the root, without the `root_subpath` segment |
| **root_subpath** | a folder name that marks a project in worktree layouts, such as `main` in `project1/main/` |
| **skipped** | a folder under the root with no project inside it within `max_depth` |
| **instance** | a project frip knows: it has a `.fripouille.yml` and is listed in the hub |
| **instance file** | a repository's own `.fripouille.yml`, declaring what its components are for, and later which unit versions it has |
| **status** | how discover reports a project: `known` (has a `.fripouille.yml`), `new` (has none) or `created` (frip just wrote one) |

### Inside a repository

| Term | Meaning |
|---|---|
| **component** | a folder inside a project with its own manifest (`go.mod`, `package.json`, `pyproject.toml`, `Package.swift`, `Cargo.toml`, a Lean lakefile, an Xcode project, Terraform files). The project root can be one |
| **manifest** | the file that makes a folder a component |
| **language** | what a component is written in: go, python, typescript, javascript, swift, rust, lean, terraform |
| **tool** | a package manager or build tool a component uses: uv, pnpm, make, docker, ... |
| **function** | what a component is for: `cli`, `rest-server`, `spa`, `browser-extension`, `app`, `library`, `github-settings` or `unknown`. Detected from files, or declared in the instance file; a declaration wins, except `unknown` |
| **evidence** | the files that gave a component's languages, tools and function away |

### Keeping repositories in sync

| Term | Meaning |
|---|---|
| **strand** | one kind of engineering config frip understands. Today: make; later terraform, github, agents |
| **fingerprint** | a hash of a file's, target's or unit's content, with line endings normalised, so equal content compares equal across repositories |
| **variant** | one distinct fingerprint of the same file path or target across the components of a group |
| **group** | the components that share languages and function, keyed `<languages>/<function>` (`go/cli`, `typescript/browser-extension`); only components in the same group are compared |
| **target** | a named rule in a Makefile or `.mk` file, with its recipe, the comments above it and its `##` help |
| **shared include** | a file `mk/<name>.mk` in a component, named `common` or after a language, with its helper files in `mk/<name>/`. Kept the same in every repository; the repository's settings and own targets stay in its `Makefile` |
| **shared target** | a target that comes from a shared include |
| **override** | a repository's own definition of a target its shared include also has. A line with only prerequisites (`qa: scenarios`) adds to the shared target and is not an override |
| **required target** | a target every component of some languages and functions should have: `help`, `qa`, `lint`, `test` everywhere; `install` for go, rust, swift |
| **local target** | a target that is neither shared nor required: listed, never compared |
| **unit** | the piece of a strand that is versioned as a whole, keyed `<strand>/<name>`; for make, a shared include with its helper files (`make/go`). A single target, a `Makefile` and other `.mk` files are never units |
| **version** | a unit's canonical content, numbered 1, 2, 3, ... per unit, kept in the store. Linear: no branches |
| **synced** | in the instance file, the version of each unit the repository last received or adopted |
| **mode** | how a unit is kept in a repository: `managed` (updated), `seeded` (written once) or `local` (never touched) |
| **doctor** | `frip doctor`: print the config, store, root and supported strands; runs without a store |
| **adopt** | `frip adopt <strand> <name>`: make a repository's committed unit (a shared include) the next version of it |
| **update** | `frip update`: bring a repository's managed units to the latest versions with a 3-way merge of each file, committed on a new branch `frip/update-<date>-<n>` |
