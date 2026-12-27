# Design

## Context

After `add-stack-detection`, `frip survey` finds projects, git facts and
components, and reads `.fripouille.yml`. Packages: `config`, `ignore`,
`discover` (finds project roots), `gitx`, `stack`, `instance`, `report`,
`survey` (orchestration), `cli`. See `proposal.md` for why.

## Goals / Non-Goals

**Goals:**

- The rename is mechanical; behaviour that existed stays tested by the
  same tests under new names.
- Every write is explicit, consented and atomic.
- Tests never need a real terminal.

**Non-Goals:**

- `frip status`, unit versions, `adopt`, `update` (later changes).
- Repairing moved or deleted repositories (`frip doctor`, later).
- Committing `.fripouille.yml` on the user's behalf.

## Decisions

### Package names

`internal/discover` already names the project-root finder, so the
orchestrator keeps its package and is renamed by role:

```text
internal/discover/  find project roots (unchanged)
internal/scan/      was internal/survey: config + discover + git + stack -> report
internal/hub/       load / save hub.yml (new leaf)
internal/instance/  read + write .fripouille.yml
internal/cli/       discover command, prompt
```

*Alternative:* keep `internal/survey` as the orchestrator name. It works,
but "survey" would then name nothing the user sees.

### Two phases: scan, then register

`scan.Run` stays read-only and returns the report plus the list of new
projects. Registration is a separate step in `cli`:

```text
scan.Run (read-only) --> report, new projects
         |
         v
for each new project (name order):
    decide: prompt (tty) | --create | --ignore | skip (no tty)
    create -> dirty? (git status --porcelain, read-only)
                yes -> prompt retry | skip  (no tty: skip + warning)
              instance.Write(.fripouille.yml)      status = created
    ignore -> hub.Ignored += path
hub.Instances += known + created
hub.Save (atomic: temp file in same dir + rename)
report.Write(stdout)
stderr: list of created repos needing review + commit
```

Keeping the scan read-only keeps the existing read-only snapshot test
meaningful: it runs without a terminal and without flags, which must
write nothing under the root.

### Prompt behind an interface

```go
type Prompter interface {
    Ask(project string, components []string) (Choice, error) // Create | Ignore | Skip
}
```

`cli` picks a terminal prompter when stdin and stderr are terminals
(`golang.org/x/term` is avoided: `os.File.Stat` and `ModeCharDevice` are
enough), otherwise a non-interactive one driven by the flags. Tests pass a
scripted prompter.

### Hub file

```yaml
instances:
  fripouille: { path: /home/me/work/fripouille/main, github: gotofritz/fripouille }
ignored:
  - /home/me/work/scratch
```

Decoded with `KnownFields(true)`. Written with sorted keys (maps are sorted
by the encoder; the list is sorted before writing). Atomic write: create a
temp file in the hub's folder, write, `fsync`, `rename`. A corrupt hub
fails before any write so it can never be overwritten with less.

### Created `.fripouille.yml`

```yaml
# Created by frip discover. Declare or correct component functions here.
components:
  tools: { function: unknown }
  ui:    { function: spa }
```

Detected functions are written as declarations so the user edits values
rather than structure. `unknown` is a valid declared value meaning "not
decided": it does not override detection.

### One ignore list in the hub

The config's `ignore` and the hub's `ignored` were two lists in two forms. There is now one, in the hub.

#### Entries are absolute path patterns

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

#### Old config

`ignore` stays in the config's raw struct only so that it can be named: if
it is present, `Load` fails with
`<file>: ignore has moved to the ignored list in <hub>; use absolute or ~/ paths`.
That is clearer than the generic unknown-key error.

#### Hand edits

The hub is loaded strictly, as it is today. Unknown keys and invalid YAML
fail, naming the file. frip writes back exactly the entries it loaded plus
its own changes, sorted and without duplicates. The hub is saved only when
its content changes, so a hand-edited file is left byte for byte as written
unless frip has something to add.

## Risks / Trade-offs

- [Discover now writes] → writes only after consent or an explicit flag,
  only `.fripouille.yml` in a new repo and the hub; the no-flag,
  no-terminal run is still read-only and tested as such.
- [Hub and config in one folder could be confused] → different names,
  the config is never written, and errors name the file.
- [Removing `--config` loses a test hook] → tests already set
  `XDG_CONFIG_HOME`.
- [Users with `ignore` in their config get an error after upgrading] →
  the error names the hub and the form to use. The fix is to cut and paste
  the entries and prefix each with the old root.
- [Comments in a hand-edited hub are lost when frip rewrites it] → the
  hub is rewritten only when something changes, and README says so.
