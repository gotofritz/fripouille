# Design

## Context

`rename-survey-to-discover` added the hub (`hub.yml` next to the config)
with an `ignored` list of absolute project paths. The config's `ignore`
(patterns relative to the root) still drives discover and component
detection. See `proposal.md` for why there should be one list.

## Goals / Non-Goals

**Goals:**

- One ignore list, in the hub, that frip appends to and the user can edit.
- Entries that do not depend on which root a run uses.

**Non-Goals:**

- Keeping comments in `hub.yml` when frip rewrites it.
- Moving entries from an old config automatically: frip never writes the
  config.

## Decisions

### Entries are absolute path patterns

```yaml
# hub.yml
ignored:
  - ~/work/archive          # a folder and everything under it
  - ~/work/clientA/*/old    # wildcards, gitignore-style
  - /home/me/work/scratch   # added by "ignore" in frip discover
```

`scan` turns each entry into a pattern anchored at the filesystem root:
`~/` is expanded to the home folder, and the leading `/` is kept, so the
existing `internal/ignore` matcher anchors it. Folders are matched by their
absolute, slash-separated path relative to `/`. Windows drive letters
become a first segment (`C:/Users/...`), which the matcher compares like
any other segment.

`discover.Options.Ignore` and the component file filter take this matcher
and an absolute base, instead of the old root-relative matcher.

*Alternative:* keep patterns relative to the root, as the config had them.
This was rejected because "ignore" in discover records one specific repo,
and a pattern relative to the root would change meaning with `--root`.

### Old config

`ignore` stays in the config's raw struct only so that it can be named: if
it is present, `Load` fails with
`<file>: ignore has moved to the ignored list in <hub>; use absolute or ~/ paths`.
That is clearer than the generic unknown-key error.

### Hand edits

The hub is loaded strictly, as it is today. Unknown keys and invalid YAML
fail, naming the file. frip writes back exactly the entries it loaded plus
its own changes, sorted and without duplicates. The hub is saved only when
its content changes, so a hand-edited file is left byte for byte as written
unless frip has something to add.

## Risks / Trade-offs

- [Users with `ignore` in their config get an error after upgrading] →
  the error names the hub and the form to use. The fix is to cut and paste
  the entries and prefix each with the old root.
- [Comments in a hand-edited hub are lost when frip rewrites it] → the
  hub is rewritten only when something changes, and README says so.
