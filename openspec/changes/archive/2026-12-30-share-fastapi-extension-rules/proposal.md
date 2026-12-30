# Share the rules for FastAPI apps and browser extensions

## Why

The `agents` strand has rules for Django apps and for command-line tools, and none for the two other kinds of project that already have code. music-tools is a FastAPI app with HTMX; it was left out of `share-django-setup` as "another framework, and one repository". anklipper and nutrisho's extension say nearly the same things about browser extensions, each in its own `AGENTS.md`.

One repository is enough: its rules are there for the next project to start with, not to be taken out of it later.

## What Changes

- A new unit, `agents/fastapi`: the rule `.agents/rules/fastapi.md`, for components with the function `fastapi-app`.
- A new unit, `agents/browser-extension`: the rule `.agents/rules/browser-extension.md`, for components with the function `browser-extension`, which frip already detects.
- A new function, `fastapi-app`, which a repository declares. frip cannot detect it: it looks at the names of files, and no name tells FastAPI.

The text of both rules is in [design.md](design.md).

After the merge, music-tools, anklipper and nutrisho each get a pull request with the rule, and an `AGENTS.md` without what the rule now says.

Not part of this:

- A rule for Rust projects beyond the one there is: griot has no code yet.
- Shared code, templates or settings files. The settings of browser extensions are in `share-swift-typescript-settings`.
- miyagi, which uses Starlette without FastAPI and is a command-line tool as well. It can declare `fastapi-app` if the rule suits it, since most of it applies.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `stack`: the function `fastapi-app`.
- `strand-agents`: the units `fastapi` and `browser-extension`, and which repositories should have them.

## Impact

- `internal/stack` and `internal/strand/agents.go`: a name and two rows, with tests.
- `.agents/rules/fastapi.md` and `.agents/rules/browser-extension.md` here, where the shared rules start. fripouille does not import them.
- User guide and glossary: the function and the units.
- `.claude/hooks/check-shared-files.sh` needs no change: it knows an agents rule by its name.
