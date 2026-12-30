# Share the settings for Swift and TypeScript

## Why

The `tooling` strand covers Python and Go only (#47). luthor's Swift settings, and the TypeScript ones that anklipper and nutrisho's extension copy from each other by hand, are the rules that the next projects should start with. They should not have to be taken out of a repository first.

## What Changes

Five units:

| Unit | Files | For | A repository's own |
|---|---|---|---|
| `tooling/swiftlint` | `swiftlint.shared.yml`, `Tests/.swiftlint.yml` | Swift | `.swiftlint.yml`, which names the shared file as its parent |
| `tooling/swift-format` | `.swift-format` | Swift | nothing: the file is the same everywhere |
| `tooling/typescript` | `tsconfig.shared.json` | TypeScript | `tsconfig.json`, which extends it |
| `tooling/eslint` | `eslint.shared.js` | TypeScript | `eslint.config.js`, which imports it |
| `tooling/browser-extension` | `eslint.extension.js`, `vitest.extension.js` with its types, `svelte.config.js`, `.prettierrc.json`, two files in `tests/setup/` | browser extensions | `eslint.config.js` and `vitest.config.ts`, which import them |

- `frip setup tooling` writes a first version of the repository's own files where there is none, so a new project works from its first commit.
- `frip status` says when a repository's own file does not use the shared one.
- `AGENTS.md` says that **one repository with code is reason enough for a unit**.

Not part of this:

- Rust: griot has no code yet.
- `make/swift`, for luthor's lint and test targets: a make unit, so a change of its own.
- markdownlint, which anklipper and the blog use with opposite rules: a decision for the user first.
- The versions of the tools.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `strand-tooling`: the five units, what makes each one used, and the first version of a repository's own files.

## Impact

- `internal/strand/tooling.go`: rows in the table, units of more than one file, units for a function, and wiring for each tool. `status`, `setup`, `adopt` and `update` already work with these.
- `.claude/hooks/check-shared-files.sh`, which is part of `agents/common`: the files of the new units.
- The user guide, the glossary and `AGENTS.md`.
- After the merge, a pull request each in luthor, anklipper and nutrisho.
