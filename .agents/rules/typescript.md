# TypeScript

Shared, and managed by frip: don't edit this file here.

- `pnpm` only; commit the lockfile.
- `make lint`: Prettier and ESLint; `make typecheck`: types.
- No `any`; narrow `unknown`.
- Explicit types on exports; infer elsewhere.
- Return typed errors for expected failures.
- Keep logic independent of UI frameworks and platform APIs; isolate them behind interfaces.
- Derive state rather than duplicate it.
- Justify every `eslint-disable` and `@ts-expect-error`; no `@ts-ignore`.

### Tests

- Vitest; `<file>.test.ts` colocated or mirrored under `tests/`.
- Testing Library for user-facing component behavior.
- In-memory interface fakes over module mocks; no network.
- Targeted tests: `make test ARGS="<path>"`.
- No business logic in barrels, configuration or entry points.
- Name tests with sentences describing expected behavior.
