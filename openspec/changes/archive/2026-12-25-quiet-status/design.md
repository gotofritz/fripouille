# Design

## Context

`status.Run` builds `Report{Root, StatusAt, Strands, ByInstance,
ByStrand}`. Each instance's strand data has per-component files,
targets, includes (with version state), overrides, missing targets, and
`missing_includes`. `by_strand` groups by `<languages>/<function>`, then
by path, then by fingerprint variant. Scan already finds projects without
`.fripouille.yml` and drops them.

## Goals / Non-Goals

**Goals:**
- A default report a person can read in one screen for a dozen repos.
- Nothing lost: `--verbose` is today's report.

**Non-Goals:**
- A human (non-YAML) table format.
- Changing what discover reports.

## Decisions

- **Summary is derived, not recomputed.** `status.Run` keeps building the
  full report; `Summarize(Report, new, missing)` turns it into the short
  one. The verbose and short reports cannot disagree.
- **Issues are sentences**, one per problem, prefixed by strand and
  component: `make .: missing targets help, install, qa`,
  `make .: include go is behind (synced 3, latest 4)`,
  `make .: missing include go`. Easy to read and to `yq '.. | .issues'`.
  An instance with nothing wrong has no `issues` key.
- **`by_strand` in the summary** is `strand -> files|targets -> path ->
  [instance/component]`, merged across language/function groups, sorted.
- **`new`** comes from the scan's projects without an instance file;
  inside an instance, scope is that instance and `new` and `missing` are
  empty, as today. **`missing`** is hub instances under the root whose
  folder does not exist.

```yaml
root: /home/me/work
status_at: "2026-12-25T09:00:00Z"
strands: [make]
by_instance:
  worker:
    path: /home/me/work/worker
    github: me/worker
    components:
      .: {languages: [go], function: cli, strands: [make]}
    issues:
      - "make .: include go is unsynced (latest 1)"
      - "make .: missing targets help, install, qa"
new:
  scratch: /home/me/work/scratch
missing:
  old: /home/me/work/old
by_strand:
  make:
    files:
      Makefile: [api/., worker/.]
      mk/go.mk: [worker/.]
    targets:
      lint: [api/., worker/.]
```

## Risks / Trade-offs

- Scripts reading the default's detailed keys break. They get the old
  output back with `--verbose`; the user's own `yq '.by_instance | keys'`
  is unaffected.
