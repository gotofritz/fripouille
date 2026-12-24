# Proposal

## Why

Survey reports a repo as one project, but the user's repos hold parts in
different languages with different jobs: nutrisho has a TypeScript browser
extension, a Python REST server and Terraform for GitHub settings; yarkie
has a Python CLI and a TypeScript SPA. Strands (the make strand and after)
must compare like with like, so survey first needs to know each part's
language and function. The design is in the v4 proposal
(`fripouille_spec_v4.md`, §3 and §5).

## What Changes

- Survey finds **components** inside each project: folders holding a
  manifest (`go.mod`, `package.json`, `pyproject.toml`, `Package.swift`,
  `Cargo.toml`, a Lean lakefile, an Xcode project, Terraform files),
  including the project root.
- Each component gets its **languages**, its **tools** (package managers
  and build tools from file names) and its **function** (cli, rest-server,
  spa, browser-extension, app, library, github-settings, or unknown), each
  with the files that gave it away.
- Detection uses file and folder **names only**. No file is parsed in this
  change, apart from the repo's own `.fripouille.yml`.
- New optional **`.fripouille.yml`** at a repo's root, committed with the
  repo. Its `components` section declares a component's function. A
  declared function wins over a detected one, and the report shows both.
  A declared component that does not exist yet is reported as intended.
- The report's project entries gain a `components` map.

### Decisions

1. Languages and tools are lists: a folder can hold `pyproject.toml` and
   `package.json`. Function is one value.
2. Function names are a fixed list in the code. An unknown name in
   `.fripouille.yml` is a warning, not an error, so one repo's file cannot
   stop a survey.
3. Function detection is conservative: a rule exists only where a file
   name is a reliable tell. Everything else is `unknown` until declared.

## Capabilities

### New Capabilities

- `stack`: what a component is, how its languages, tools and function are
  detected from file names, and how `.fripouille.yml` declares functions.

### Modified Capabilities

- `survey`: project entries in the report gain `components`.

## Impact

- New leaf packages `internal/stack` (rule table and component finder) and
  `internal/instance` (reads `.fripouille.yml`). `internal/survey` combines
  them; `internal/report` gains the component model. `AGENTS.md`
  Architecture and `README.md` are updated.
- No new dependencies.
- Comes before `add-make-strand`, which will be re-scoped on top of it.
