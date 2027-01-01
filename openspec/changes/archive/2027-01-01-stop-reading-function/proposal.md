# Stop reading `function`

## Why

Tags replaced `function` in `.fripouille.yml`. frip kept reading the old word so that the repositories could change one by one. All of them have (#116).

## What Changes

- **BREAKING**: `function` is a field that frip does not know, as any other. frip names it in a warning and leaves the file's content out.
- Its translation to tags and its own warning are gone.

There is no proposal review of its own: the user asked for the removal once the last repository had changed.

## Capabilities

### Modified Capabilities

- `stack`: "Functions declared before tags" is removed.

## Impact

`internal/instance`, the user guide and the Architecture in `AGENTS.md`. A copy of a repository that is not pulled yet can still have the old word: `frip status --pull` brings it up to date.
