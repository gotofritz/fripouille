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
  - frip creates the store the first time it needs it.
  - frip commits every change it makes to the store.
  - frip never pushes. The user may add a remote to back the store up or to
    share it between machines.
  - The config stays in `~/.config/fripouille` and is never put in the
    store.
- **`hub.yml` moves into the store**, so frip's state is versioned along
  with the units. A `hub.yml` left in the config folder by
  `rename-survey-to-discover` is moved into the store on the first run.
- A **unit** is one syncable file, keyed `<strand>/<function>/<path>`. The
  path is relative to the file's component, so units compare like with
  like.
- The hub gains **`units`**: numbered versions per unit. Each version
  records where it came from (instance, commit, path) and its fingerprint.
  Its **content** is saved in the store at `units/<unit key>/<N>`, so every
  version can be read and diffed even if the repository it came from is
  gone.
- `.fripouille.yml` gains **`synced`**: for each unit, the version the
  repository last received or adopted, the file's path and its mode
  (`managed`, `seeded` or `local`).
- New command **`frip adopt <file>`**, run inside an instance:
  - The file's committed content becomes the unit's next version, saved and
    committed in the store.
  - Versions stay **linear**: adopt is refused unless the repository is
    synced to the latest version, as git refuses a non-fast-forward push.
- `frip status` reports each strand file's unit key and version state:
  `current`, `behind`, `modified`, `unsynced` or `untracked`.

### Decisions

1. Plain integers per unit, assigned by frip. Semver would need a
   judgment on minor versus major, which belongs to the later model phase.
2. Nothing is numbered automatically: the first version of a unit is an
   explicit `adopt`.
3. Modes are recorded now, but only `managed` changes behaviour, in
   `add-update`.
4. One file per version (`units/<key>/<N>`), rather than one file per unit
   with versions found through git history. Reading a version is then a
   plain file read. Git still keeps the history, gives a backup, and lets
   the store be synced between machines.
5. The store is a separate folder from the config. The user edits the
   config, and frip commits the store, so the two never mix.

## Capabilities

### New Capabilities

- `store`: where the store lives, that it is a git repository frip
  commits to, and that it must be clean before frip writes.
- `versions`: unit identity, canonical versions with their content in the
  store, and synced provenance in `.fripouille.yml`.
- `adopt`: the `frip adopt` command and its rules.

### Modified Capabilities

- `hub`: the hub lives in the store, and an old `hub.yml` is moved there.
- `config`: a new optional `store` setting.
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
  - `internal/cli` gets the new `adopt` command.
  - `gitx` gains a read-only query for "is this file clean and committed".
- `AGENTS.md` Architecture changes: frip still never writes git in a
  user's repository, and the store is the one exception, which frip owns.
- No new dependencies.
- Applied after `add-make-strand`.
