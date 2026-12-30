# Design

## Context

What each tool can start from, tried with SwiftLint 0.63.2, ESLint 10, TypeScript 5.9 and 6.0, and Vitest 4.1:

| Tool | Another file as a start? |
|---|---|
| SwiftLint | yes: `parent_config`. The lists of the two files are added together, also for a `.swiftlint.yml` in a folder below |
| swift-format | no |
| TypeScript | yes: `extends`, which can name several files |
| ESLint, Vitest | yes: the settings are JavaScript, so a file can import another |
| Prettier | not from JSON |

## Goals / Non-Goals

**Goals:** a new Swift or TypeScript project has the rules on its first day. The two extensions stop being copies.

**Non-Goals:** other rules than today's. Settings for a kind of project that does not exist yet, such as React.

## Decisions

### What is shared is what the tools now check

The files were split on copies of the three repositories, and the settings in force compared before and after:

| | Compared | Result |
|---|---|---|
| luthor | the rules SwiftLint has on, and its findings | the same, none |
| anklipper, nutrisho's extension | `eslint --print-config` for a plain, a Svelte and a settings file; findings of ESLint, Prettier and `tsc`; the list of tests | the same |

### One unit for browser extensions

Both extensions use WXT and Svelte, and their settings for Vitest, Svelte, Prettier and part of ESLint make sense together only. As one unit they get one version, and `not_needed` takes one line. It is for components with the function `browser-extension`, which frip already detects.

`eslint.shared.js` has no Svelte in it: its import would fail in a project that has not installed the plugin.

### The rule for ports and adapters is shared, its folders are not

Both extensions forbid `browser.*` and Svelte in their domain code, in the same words and for different folders. The shared file exports a function that takes the folders:

```js
import { domain, extension } from "./eslint.extension.js";
import { first, last } from "./eslint.shared.js";

export default [...first, ...extension, domain(["src/core/**/*.ts"]), ...last];
```

`last` turns off what Prettier decides, so it must stay last.

### luthor's exception stays in luthor

`cyclomatic_complexity: ignores_case_statements` is there because of its event types. The rest of `.swiftlint.yml`, except the folders to check, is shared.

`Tests/.swiftlint.yml` allows force unwraps in tests, which is what the shared Swift rules for agents say too, so it is in the unit.

### Packages are named, not installed

The shared files import packages. frip runs nothing from a project, so `setup` lists those that `package.json` does not name, and the pull request stays open. The alternative, writing to `package.json`, would leave the lockfile wrong.

### The files end in `.js`

They need `"type": "module"` in `package.json`, as both repositories have. `vitest.extension` is JavaScript too: Vite warns about an import of a TypeScript file without its extension, and TypeScript complains about one with it. `vitest.extension.d.ts` gives its type: without it, `tsc` refuses the import in a strict project.
## Risks / Trade-offs

- [A shared file needs a newer version of a plugin than a repository has] → the checks of its pull request fail.
- [nutrisho is on TypeScript 6 and anklipper on 5.9] → the five compiler options are the same in both.
- [A repository's hook reformats a shared file] → the files are formatted with Prettier's defaults before they are adopted, which is what both use.

## Migration Plan

1. Merge this.
2. luthor: split `.swiftlint.yml`, then `frip adopt tooling swiftlint --pr` and `frip adopt tooling swift-format --pr`.
3. anklipper: split its files, then adopt the other three units.
4. nutrisho: `frip setup tooling --pr --component extension`, and shorten its own files on that branch.
