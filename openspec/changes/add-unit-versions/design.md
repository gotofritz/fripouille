# Design

## Context

After `rename-survey-to-discover` and `add-make-strand`: the hub
(`internal/hub`, atomic writes, instances and ignored list), the instance
file (`internal/instance`, components), `frip status` with strands,
components and fingerprints. See `proposal.md` for why.

## Goals / Non-Goals

**Goals:**

- Version numbers are canonical and linear per unit.
- `adopt` either fully succeeds (hub and instance file both updated) or
  changes nothing.
- Status computes version states from fingerprints alone, with no git
  calls beyond what it already makes.

**Non-Goals:**

- Applying versions to other repositories (`add-update`).
- Repairing pointers to missing repositories (`add-update` needs content
  and does the repair; `frip doctor` later).
- Templates, conditional units, seeded/local behaviour.

## Decisions

### Hub shape

```yaml
instances: { ... }
ignored: [ ... ]
units:
  make/cli/mk/go.mk:
    versions:
      "1": { from: timbuktu,   commit: 1c0ffee, path: mk/go.mk, fingerprint: "sha256:c210..." }
      "2": { from: fripouille, commit: a939817, path: mk/go.mk, fingerprint: "sha256:77de..." }
```

Version numbers are map keys so the file diffs cleanly; the latest is the
highest key. The full 64-hex digest is kept alongside the short form in
memory only: the hub stores the short form shown everywhere else.

### Adopt sequence

```text
find instance (walk up from cwd to a folder with .fripouille.yml under root)
resolve file -> strand (strand.All) -> component (stack) -> unit key
git: file tracked and clean?            no  -> refuse
fingerprint committed content (git show HEAD:path, not the working file)
hub latest == none                      -> version 1
synced == latest                        -> latest+1   (same fp -> no new version)
synced != latest, or no synced entry    -> same fp as latest? record synced : refuse
write hub (atomic), then write .fripouille.yml (atomic)
```

Two files are written. If the second write fails after the first
succeeded, the hub has a version the instance does not record: harmless,
because the next `adopt` from that instance sees "never synced" with the
same fingerprint and records it. So the order is hub first.

*Alternative:* lock file plus journaling for true atomicity across both
files. Not worth it for one user on one machine.

### Status version states

From the hub's latest version, the instance's `synced` entry and the
file's fingerprint (already computed): no versions -> `untracked`; no
synced entry -> `unsynced`; fingerprint != synced version's -> `modified`;
synced < latest -> `behind`; else `current`.

## Risks / Trade-offs

- [Function changes reshuffle unit keys] (a component re-declared from
  `unknown` to `cli`) → the old key's versions remain; status shows the
  file as `untracked` under the new key. A later `frip doctor` can offer
  to move versions. Documented, not automated.
- [Two machines, two hubs] → out of scope: one user, one machine; the hub
  can be kept in a dotfiles repo, which shows conflicts as git conflicts.
