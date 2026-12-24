# Proposal

## Why

The v4 design (`fripouille_spec_v4.md`, §4 and §6) splits frip into
commands with distinct jobs. `frip survey` becomes `frip discover`: the one
command that looks at every repository under the root, tells known ones
from new ones, and offers to register the new ones. Registration needs a
place to live, so this change also adds the hub. One hub per machine also
means one set of canonical version numbers later, so `--config` goes.

## What Changes

- **BREAKING** `frip survey` is renamed `frip discover`. Discovery,
  git facts, components and the report stay as they are; the report's
  `surveyed_at` becomes `discovered_at`. (Unreleased, so no alias.)
- A project is **known** when it has `.fripouille.yml`, **new** otherwise.
- On a terminal, `discover` asks per new project: **create** its
  `.fripouille.yml` (prefilled with detected components, not committed),
  **ignore** it, or **skip**. Without a terminal it never prompts: it lists
  new projects with a hint and exits 0, or applies `--create` / `--ignore`
  to all of them.
- `discover` never creates `.fripouille.yml` in a repo with uncommitted
  changes: on a terminal it asks retry or skip, without one it skips with a
  warning.
- The run ends with the list of repos that got a new `.fripouille.yml` and
  need the user to review and commit it.
- Known projects get a one-line summary of their `.fripouille.yml`.
- New **hub** file, `~/.config/fripouille/hub.yml` next to the config,
  written only by frip: registered `instances` and the `ignored` list.
- **BREAKING** `--config` is removed. The config file is read-only to frip;
  the ignored list lives in the hub, not in the config's `ignore`.

- **One ignore list**, the hub's `ignored`. **BREAKING:** `ignore` is
  removed from the config, and an old config fails with an error pointing
  to the hub. Entries are absolute or `~/` paths with gitignore-style
  wildcards, matched against absolute folder paths, so they hold for any
  `--root`. They apply to discover and to component detection. The user can
  edit the list by hand, for example to undo an "ignore".

### Decisions

1. Ignoring a repository writes the hub, never the hand-edited config.
2. `discover` creates `.fripouille.yml` but never commits it; the user
   reviews and commits. Creating branches and PRs per repo would be the
   ideal, but is a later change.
3. Instances whose folder disappeared are reported, not removed. Repair is
   for a later `frip doctor`.

## Capabilities

### New Capabilities

- `discover`: the `frip discover` command. It takes over every survey
  requirement and adds known/new status, the registration prompt, the
  no-terminal behaviour and hub registration.
- `hub`: where the hub lives, what it holds and how it is written.

### Modified Capabilities

- `stack`: files are left out by the hub's `ignored` list.
- `survey`: every requirement moves to `discover`; the capability is
  retired.
- `config`: `--config` and `ignore` are removed, and the config is never
  written.

## Impact

- `internal/cli`: `survey` command renamed `discover`, `--config` removed,
  `--create` / `--ignore` added, a prompt behind an interface so tests need
  no terminal.
- New leaf package `internal/hub` (load, save atomically). New writer in
  `internal/instance` for `.fripouille.yml`. `internal/survey` becomes
  `internal/scan` (see design). `README.md` and `AGENTS.md`
  updated (discover is no longer purely read-only).
- Written against the specs as they will be after `add-stack-detection`
  is archived; it is applied after that change.
