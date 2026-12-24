# Proposal

## Why

`frip status` shows variants by fingerprint, but nothing says which variant
is canonical or how far each repository is from it. The v4 design
(`fripouille_spec_v4.md`, §4, §5, §7) puts canonical version numbers first
and wants a way for a repository to send an improvement back: `frip adopt`.
Later updates also need these versions as their merge base.

A version number alone cannot be diffed. Neither can a pointer to a commit
in some repository, once that repository moves, is rewritten or is
deleted. So the canonical content needs a home of its own. That home is
the **store**: a git repository that frip owns, kept apart from the config
that the user writes by hand.

## What Changes

- New **store**: a git repository at `$XDG_DATA_HOME/fripouille`
  (`~/.local/share/fripouille` by default). A `store` setting in the config
  can point it elsewhere.
  - `frip init` creates the store.
  - frip commits every change it makes to the store.
  - frip never pushes. The user may add a remote to back the store up or to
    share it between machines.
  - The config stays in `~/.config/fripouille` and is never put in the
    store.
- New command **`frip init`**, which sets frip up on a machine:
  - On a terminal, it asks for the store folder and the root, suggesting
    the config's values or the defaults. Without a terminal it takes
    `--store`, `--root` or `--yes`.
  - It creates the store (a git repo with an empty, committed `hub.yml`).
    If the chosen folder is already a store, for example one cloned from
    another machine, it uses that store unchanged.
  - It records the root in the hub. It writes a config only when the
    store is not in its default place, holding just `store`. It never
    changes an existing config: it prints the lines to change instead.
- **The root moves from the config to the hub**, next to the `ignored`
  list, since both say where frip looks. The config keeps only `store`,
  `root_subpath` and `max_depth`, so with the default store frip needs no
  config at all. `--root` still overrides the hub's root for one run. A
  config that still has `root` is refused with an error that points to
  `frip init`, which offers that root and records it in the hub.
- **The store is required.** Every command except `init`, `version` and
  `help` stops and says to run `frip init` when the store has no
  `hub.yml`. A missing config is still fine: frip then looks for the store
  at its default location.
- **`hub.yml` moves into the store**, so frip's state is versioned along
  with the units. `frip init` brings in a `hub.yml` left in the config
  folder by `rename-survey-to-discover`.
- A **unit** is one required item of a strand, keyed
  `<strand>/<languages>/<function>/<name>` with the same groups as
  `frip status`. For make, the units are the required targets
  (`make/go/cli/test`). A whole Makefile is never a unit: it always mixes
  shared targets with local ones, so syncing it as one file would
  overwrite the local ones. Local targets are never units.
- The hub gains **`units`**: numbered versions per unit. Each version
  records where it came from (instance, commit, path) and its fingerprint.
  Its **content** is saved in the store at `units/<unit key>/<N>`, so every
  version can be read and diffed even if the repository it came from is
  gone.
- `.fripouille.yml` gains **`synced`**: for each component and unit, the
  version the repository last received or adopted, the path of the file
  holding it and its mode (`managed`, `seeded` or `local`).
- New command **`frip adopt <strand> <item>`** (for example
  `frip adopt make test`), run inside an instance. The strand is named so
  that a later strand's items (a skill called `test`) cannot clash:
  - The target's committed text, in the component holding the current
    folder (or `--component`), becomes the unit's next version, saved and
    committed in the store. Local targets are refused.
  - Versions stay **linear**: adopt is refused unless the repository is
    synced to the latest version, as git refuses a non-fast-forward push.
- `frip status` reports each required target's unit key and version
  state: `current`, `behind`, `modified`, `unsynced` or `untracked`.

### Decisions

1. Plain integers per unit, assigned by frip. Semver would need a
   judgment on minor versus major, which belongs to the later model phase.
2. Nothing is numbered automatically: the first version of a unit is an
   explicit `adopt`.
3. Modes are recorded now, but only `managed` changes behaviour, in
   `add-update`. `seeded` and `local` behaviour is issue #17.
4. One file per version (`units/<key>/<N>`), rather than one file per unit
   with versions found through git history. Reading a version is then a
   plain file read. Git still keeps the history, gives a backup, and lets
   the store be synced between machines.
5. The store is a separate folder from the config. The user edits the
   config, and frip commits the store, so the two never mix.
6. `init` is part of this change rather than its own, because its main
   job is creating the store.
7. Only `init` writes the config, and only when no config exists and the
   store is moved, so frip never rewrites a file the user has edited.
8. The root lives in the hub, not the config: the root and the ignored
   list both say where frip looks, and keeping them together means a
   machine with the default store needs no config. Both hold absolute or
   `~/` paths, so a store shared between machines assumes the same folder
   layout on each.

## Capabilities

### New Capabilities

- `store`: where the store lives, that it is a git repository frip
  commits to, and that it must be clean before frip writes.
- `init`: the `frip init` command, and the rule that the other commands
  need the store.
- `versions`: unit identity, canonical versions with their content in the
  store, and synced provenance in `.fripouille.yml`.
- `adopt`: the `frip adopt` command and its rules.

### Modified Capabilities

- `hub`: the hub lives in the store, holds the `root`, and an old
  `hub.yml` is moved there.
- `config`: a new optional `store` setting; `root` is removed and an old
  one is refused. `init` may create the config file.
- `discover`: without `--root`, the root comes from the hub.
- `status`: version state per strand file.

## Impact

- New `internal/store` package:
  - It finds the store, runs `git init` when it is missing, checks that it
    is clean, writes files and commits them.
  - It is the only code that runs git commands that write. It runs them
    only inside the store, and only `init`, `add` and `commit`.
  - Like `scan`, it sits above the leaf packages (`gitx`, `hub`).
- Other packages:
  - `internal/hub` gains `units`, and its path comes from the store.
  - `internal/instance` gains `synced` read and write.
  - `internal/config` gains `store`.
  - `status` computes version states.
  - `internal/cli` gets the new `init` and `adopt` commands, and a check
    for the store before the other commands run.
  - `gitx` gains a read-only query for "is this file clean and committed".
- `AGENTS.md` Architecture changes: frip still never writes git in a
  user's repository, and the store is the one exception, which frip owns.
- No new dependencies.
- Applied after `add-make-strand`.
