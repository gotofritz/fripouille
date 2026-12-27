# TypeScript

Shared, and managed by frip: don't edit this file here.

- `pnpm` only, with the lockfile; Node is pinned in `.nvmrc`.
- Prettier for formatting, ESLint for linting (`make lint`); types checked by `make typecheck`.
- Keep `strict` on. Never `any`; use `unknown` and narrow it.
- Explicit types on exports; let inference do the rest.
- Validate data from outside (network, storage, messages) before trusting its type.
- Return typed errors for expected failures; never swallow a rejected promise.
- Keep logic in plain modules, free of the UI framework and platform APIs; put those behind interfaces.
- Components stay small, with derived state rather than duplicated state, and accessible controls and labels.
- Justify every `eslint-disable` and `@ts-expect-error`; use sparingly, and never `@ts-ignore`.

### Tests

- Vitest; `<file>.test.ts` beside the source or mirrored under `tests/`.
- Test components through what the user sees and does, with Testing Library.
- In-memory fakes for interfaces rather than module mocks; no network.
- Targeted tests: `make test ARGS="<path>"`.
