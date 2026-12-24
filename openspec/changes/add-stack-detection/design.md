# Design

## Context

Survey today finds projects and their git facts (`internal/discover`,
`internal/gitx`, `internal/survey`, `internal/report`). Project entries
have an empty `strands` map reserved for strand changes. See
`proposal.md` for why components come first. `AGENTS.md` rules apply:
leaf packages do not depend on each other, no global mutable state, 85%
coverage per package, survey stays read-only.

## Goals / Non-Goals

**Goals:**

- One walk per project finds every component and its markers.
- Adding a language, tool or function rule is one table row plus a test.
- Detection is deterministic and reads no file except `.fripouille.yml`.

**Non-Goals:**

- Parsing manifests (dependencies, entry points) to guess function.
- Assigning non-manifest files (Makefile, `.github/`) to components: that
  comes with strands.
- Writing `.fripouille.yml`: `discover` will offer that in a later change.

## Decisions

### Two new leaf packages

```text
internal/stack/     rule tables, component finder, Component model
internal/instance/  read and validate .fripouille.yml
internal/survey/    for each project: stack.Find + instance.Load -> merge
```

`stack` knows nothing about the instance file and `instance` knows nothing
about detection, so each is tested alone. `survey` merges: declared
function wins, declared-only components get `Exists: false`.

*Alternative:* one package for both. Simpler wiring, but mixes a
filesystem walk with YAML validation, and the instance file will grow
(`synced`, later changes) independently of detection.

### Rules as data

```go
type rule struct {
    tag   string   // "go", "pnpm", "browser-extension"
    globs []string // matched against names in the component folder
}

func languageRules() []rule { ... } // fresh slice per call, no globals
func toolRules() []rule     { ... }
func functionRules() []rule { ... } // ordered: first match wins
```

Globs are matched with `path.Match` against entry names in the component
folder. The two rules that look below it (`cmd/*/main.go`, the extension
`preview/` case) are expressed as relative globs from the component
folder. Manifests are the union of the language markers that define a
component; `lean-toolchain` and `tsconfig*.json` refine languages but do
not make a folder a component on their own.

### File list from git, with a walk as fallback

`stack` works on a list of slash-separated paths relative to the project
root and never touches the filesystem itself:

```go
func Find(files []string, opts Options) []Component  // pure: easy to table-test
```

`survey` gets that list from git, which already knows the repo's ignore
rules (`.gitignore`, `.git/info/exclude`, the global excludes file):

```text
git ls-files -z --cached --others --exclude-standard
```

This is read-only, lists tracked files plus untracked files that are not
ignored, never descends into ignored folders (so `node_modules` costs
nothing), and reports an untracked nested repository as a single
`lib/` entry, which is dropped. Submodules appear as one gitlink path and
are dropped the same way. It is a new read-only query in `gitx`, with the
same flags and timeout as the others.

Without `.git` or without git, `survey` walks the project with
`filepath.WalkDir` (no symlinks, depth `MaxDepth + 1`, the fixed skip list
from the spec, nested project roots skipped) and passes the same kind of
list. Both paths then drop hidden folders and `ignore` matches (relative
to the survey root, as discovery does) before calling `stack.Find`.

Directory markers (`*.xcodeproj`, `*.xcworkspace`) are recognised from
any path segment with that suffix, since git lists their contents, not the
folders. A component is the folder of a marker, kept when its depth is at
most `MaxDepth`. A `*.tf` folder below an existing Terraform component is
folded into it.

*Alternative:* a hard-coded skip list everywhere. Simpler, but it misses
each repo's own ignores (Swift `.build`, a custom `tmp/`) and needs
maintaining.

### The instance file

```yaml
components:
  tools:  { function: cli }
  server: { function: rest-server }
```

Decoded with `KnownFields(true)` like the user config. Errors become
warnings (spec: one repo's file never stops a survey). Paths are cleaned
and must stay inside the project (`..` is a warning and the entry is
dropped).

### Report shape

```yaml
by_project:
  yarkie:
    path: /home/me/work/yarkie
    github: gotofritz/yarkie
    branch: main
    head: 1a2b3c4
    components:
      tools:
        exists: true
        languages: [python]
        tools: [uv]
        function: cli
        function_detected: unknown
        function_declared: cli
        evidence: [tools/pyproject.toml, tools/uv.lock]
      ui:
        exists: true
        languages: [typescript]
        tools: [pnpm]
        function: spa
        function_detected: spa
        function_declared: ""
        evidence: [ui/package.json, ui/pnpm-lock.yaml, ui/tsconfig.json, ui/vite.config.ts]
    strands: {}
```

All lists sorted, empty lists render as `[]`, so output stays byte-stable.

## Risks / Trade-offs

- [File-name rules misdetect, e.g. a `vite.config.ts` used only for tests]
  → function is a hint; `.fripouille.yml` overrides it, and the report
  shows both values.
- [Deep monorepos exceed `max_depth`] → the same setting as discovery;
  the user can raise it. Reusing it avoids a second depth setting.
- [Walking large trees is slow] → git skips ignored folders; the fallback
  walk has a depth limit and skip list; only names are read, never
  contents.
- [git ls-files timeout on a huge repo] → the usual per-call timeout; on
  timeout, fall back to the walk and warn.

## Open Questions

- Whether `library` gets a detection rule (for example `Package.swift`
  with no app target) can wait: it changes only a table row.
