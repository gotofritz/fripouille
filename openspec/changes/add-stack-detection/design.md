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

### One walk per project

`stack.Find(root string, opts Options)` walks with `filepath.WalkDir` to
`MaxDepth` below the project root, skipping the folders from the spec
(the `ignore` matcher is passed in, relative to the survey root, as
discovery does). Each folder's entry names are read once (`os.ReadDir`)
and checked against all tables. A folder holding `*.tf` whose parent
chain already has a Terraform component is folded into that component.
`*.xcodeproj` folders are matched as entries and not descended into.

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
- [Walking large trees is slow] → depth limit and skip list; only names
  are read, never contents.

## Open Questions

- Whether `library` gets a detection rule (for example `Package.swift`
  with no app target) can wait: it changes only a table row.
