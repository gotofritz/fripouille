# Design

## Context

After `rename-survey-to-discover` and `add-make-strand`: the hub
(`internal/hub`, atomic writes, instances and ignored list, kept next to
the config), the instance
file (`internal/instance`, components), `frip status` with strands,
components and fingerprints. See `proposal.md` for why.

## Goals / Non-Goals

**Goals:**

- Every canonical version can be read and diffed from the store alone.
- Version numbers are canonical and linear per unit.
- `adopt` either fully succeeds (hub and instance file both updated) or
  changes nothing.
- Status computes version states from fingerprints alone, with no git
  calls beyond what it already makes.

**Non-Goals:**

- Applying versions to other repositories (`add-update`).
- Pushing or pulling the store (the user adds a remote by hand if they
  want one).
- Templates, conditional units, seeded/local behaviour (issue #17).

## Decisions

### The store

```text
~/.config/fripouille/          written by the user, never by frip; optional
  fripouille.yml               store, root_subpath, max_depth
~/.local/share/fripouille/     the store: a git repo, written and committed by frip
  .git/
  hub.yml                      root, instances, ignored, units (versions + provenance)
  units/
    make/go/cli/test/
      1                        text of version 1 of the target, byte for byte
      2
```

New package `internal/store`, which sits above the leaf packages as `scan`
does (it uses `gitx` and `hub`):

```go
type Store struct{ dir string; git *gitx.Runner }

func Open(dir string, git *gitx.Runner) *Store         // nothing written yet
func (s *Store) Hub() (hub.Hub, error)                 // missing store or hub -> empty
func (s *Store) Version(key string, n int) ([]byte, error)
func (s *Store) Commit(ctx, msg string, h hub.Hub, files map[string][]byte) error
```

`Commit` runs these steps in order:

1. Refuse if `status --porcelain` is not empty.
2. Write the new files, and `hub.yml` atomically.
3. `git add` those paths only.
4. `git commit -m msg`.

`git init` runs only from `init`. If a step after 2 fails, the files it wrote are removed and `hub.yml` is
restored from `HEAD`, so a failed `Commit` leaves the store clean.

Running git in the store goes through a small fixed set of methods: `init`,
`add -- <paths>` and `commit`, using the runner's safe environment. The
author is `frip <frip@localhost>`, passed as `-c user.name/-c user.email`,
so the store works without a git identity. There is no generic "run git"
for the store, and the runner for users' repositories stays read-only.

`discover` (from `rename-survey-to-discover`) moves to `Store.Commit` for
its hub writes.

### `frip init` and the store check

```text
root PersistentPreRunE: command is not init/version/help
    store dir = config.store | $XDG_DATA_HOME/fripouille | ~/.local/share/fripouille
    no <store>/hub.yml -> error "no frip store at <dir>: run frip init"

frip init
    offered store = config.store | default
    offered root  = hub.root of that store | old config root | cwd
    tty: ask both (enter = offered)  | flags --store/--root | --yes | else error
    store dir:
        has .git and hub.yml          -> use it; root differs -> set hub.root, Store.Commit
        missing or empty              -> git init; hub = old ~/.config hub.yml | empty
                                         hub.root = root; Store.Commit("init"); remove old hub.yml
        anything else                 -> error naming the folder
    config:
        missing, default store -> not written
        missing, moved store   -> write "store: <dir>\n" (as typed, ~/ kept)
        exists                 -> unchanged; print the store: line if it differs,
                                  and "delete the root: line" if it has one

root for discover and status: --root | hub.root (~/ expanded) | cwd
```

The config is written with plain text, not by marshalling, so `~/` stays
as typed and the file reads like a hand-written one. The hub's `root` is
kept as typed too (`~/work`), and expanded only when read, like the
`ignored` entries. `config.Load` refuses `root` the way it refuses
`ignore`; `init` reads the old value from the raw file instead, so it can
offer it. The store is created
before the config is written: if writing the config fails, the user can
run `init` again, and it finds the store and uses it.

Prompts go through the same `Prompter` approach as `discover`'s, with a
scripted prompter in tests.

*Alternative:* create the store silently on the first write, as
`rename-survey-to-discover` does for the hub. It was rejected because the
store is the user's canonical data: where it lives should be the user's
explicit choice, made once.

*Alternative 1:* the config folder is the git repository. This was
rejected because the user's hand edits to `fripouille.yml` would mix with
frip's commits, and the store would refuse to write whenever the config
had unsaved edits.

*Alternative 2:* one file per unit, with versions as commits or tags. That
gives nicer `git log -p`, but reading a version needs git, and the mapping
from version to commit has to be kept somewhere. A file per version can be
read with a plain file read, and `git diff --no-index 1 2` still compares
any two versions.

### Hub shape

```yaml
root: ~/work
instances: { ... }
ignored: [ ... ]
units:
  make/go/cli/test:
    versions:
      "1": { from: timbuktu,   commit: 1c0ffee, path: Makefile, fingerprint: "sha256:c210..." }
      "2": { from: fripouille, commit: a939817, path: mk/go.mk, fingerprint: "sha256:77de..." }
```

Version numbers are map keys so the file diffs cleanly, and the latest
version is the highest key. `from`, `commit` and `path` are provenance:
they say where a version came from, and nothing reads content through
them.

### Units are required items, not files

A Makefile always holds shared targets next to local ones, so a whole-file
unit could never be synced without overwriting the local ones. Units are
therefore the items a `Requirer` strand says every component of a group
needs: for make, the rows of `requiredTargets`. The key uses the same
`<languages>/<function>` group as `frip status`, so a version is only ever
compared with, and later merged into, components of the same group.
`synced` is keyed by component, because one instance can have several
components of the same group (each with its own `test`). A later strand
made of whole files would key its units by path instead of item name.

### Adopt sequence

```text
strand = the first argument; must be in strand.All() and a Requirer
find instance (walk up from cwd to a folder with .fripouille.yml under root)
component = --component | nearest component above cwd | "."
targets of the component from its committed Makefiles (git show HEAD:path)
target missing -> refuse; not in Required(languages, function) -> refuse (local)
unit key = make/<languages>/<function>/<target>
git: holding file tracked and clean?    no  -> refuse
fingerprint the committed target text
hub latest == none                      -> version 1
synced == latest                        -> latest+1   (same fp -> no new version)
synced != latest, or no synced entry    -> same fp as latest? record synced : refuse
store.Commit("adopt <key> v<N> from <instance>", hub, {units/<key>/<N>: content})
then write .fripouille.yml (atomic)
```

There are two writes: one store commit, then the instance file. If the
second write fails after the first succeeded, the store has a version that
the instance does not record. That is harmless: the next `adopt` from that
instance sees "never synced" with the same fingerprint, and records it. So
the store is written first.

*Alternative:* lock file plus journaling for true atomicity across both
files. Not worth it for one user on one machine.

### Status version states

Per required target, from the hub's latest version, the component's
`synced` entry and the target's fingerprint (already computed): no versions -> `untracked`; no
synced entry -> `unsynced`; fingerprint != synced version's -> `modified`;
synced < latest -> `behind`; else `current`.

## Risks / Trade-offs

- [Language or function changes reshuffle unit keys] (a component
  re-declared from `unknown` to `cli`, or gaining a language) → the old
  key's versions remain; status shows the target as `untracked` under the
  new key. Moving them is issue #18, likely
  part of `frip doctor` (issue #14). Documented, not automated.
- [The root and ignored paths are per machine, yet sit in a store that
  may be shared] → both use `~/` paths, so machines with the same layout
  share them as is; `frip init` on a machine with another layout sets its
  root, and that change shows up as a commit in the store.
- [Two machines, two stores] → this is out of scope: one user, one
  machine. Because the store is a git repository, the user can add a
  remote and push or pull it by hand, and conflicts then show up as git
  conflicts.
- [frip now commits to a git repository] → it commits only to the store,
  which it owns, only through `Store.Commit`, and only after checking the
  store is clean. Users' repositories are still never written through git.
- [A version's content is lost if the store is deleted] → the store is a
  plain git repository the user can back up or push. The provenance in
  `hub.yml` still names where each version came from.
