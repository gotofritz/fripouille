# Proposal

## Why

`frip status` prints every file and target of every component with its
dates and fingerprints, and groups the comparison by fingerprint variant.
That detail answers "how exactly do these differ", but the everyday
question is shorter: which repositories frip knows, what they hold, and
what needs attention. Today the answer is buried, and repositories frip
does not know yet are not shown at all.

## What Changes

- **New default report**, short:
  - `by_instance`: each instance's `path`, `github`, and `components`,
    each with its `languages`, `function` and the `strands` it has files
    in (names only), plus an `issues` list: missing required targets,
    missing shared includes, and shared includes that are `behind`,
    `modified` or `unsynced`.
  - `new`: projects under the root with no `.fripouille.yml` (the ones
    `frip discover` calls new), by name with their path.
  - `missing`: instances in the hub whose folder no longer exists.
  - `by_strand`: for each strand, every file path and target name with
    the `instance/component` names it is `in`. No dates, fingerprints,
    variants or language/function groups.
- **`--verbose`** gives today's full report unchanged, plus the `new` and
  `missing` sections.
- `root`, `status_at` and `strands` stay at the top of both reports, and
  `by_instance` keeps its name and keys, so `yq '.by_instance | keys'`
  works on both.

## Capabilities

### New Capabilities

(none)

### Modified Capabilities

- `status`: the default report becomes the summary above; the current
  detail moves under `--verbose`; projects without `.fripouille.yml` and
  hub instances whose folder is gone are listed.

## Impact

- `internal/status`: a summary built from the existing report; `new` and
  `missing` from the scan and the hub.
- `internal/cli/status.go`: `--verbose`.
- Golden files: the current ones become the verbose ones, plus new
  default ones. README Status section.
- Breaking for scripts that read `by_strand` details or per-file data
  from the default output: they need `--verbose`.
