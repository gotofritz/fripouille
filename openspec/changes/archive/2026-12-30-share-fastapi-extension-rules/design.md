# Design

## Context

What each repository says today, and where it goes:

| Rule | music-tools | anklipper | nutrisho's extension |
|---|---|---|---|
| Thin routes, rules in a domain without HTTP | yes | | |
| Clock and random generator injected | yes | | |
| HTML fragments, plain-form fallback, `htmx` vendored | yes | | |
| Only `src/platform/` calls `browser.*` | | yes | yes |
| Entry points only wire | | yes | yes |
| An in-memory fake for each port | | yes | yes |
| A ceiling for permissions, never `<all_urls>` | | yes | yes |
| Nothing from a page is logged | | yes | yes |
| Host permission checked at run time | | yes | |
| Try it by hand in Firefox | | | yes |

## Goals / Non-Goals

**Goals:** a new FastAPI app or browser extension starts with the rules that the existing ones arrived at.

**Non-Goals:** new rules. Each line below is in one of the three repositories already, or in `agents/django` for the same HTMX pages.

## Decisions

### The function is `fastapi-app`

It matches `django-app`, and `rest-server` stays for a server that answers with JSON. It is declared, not detected. Reading `pyproject.toml` would tell, but `stack` never opens a file, and one line in `.fripouille.yml` is cheaper than changing that.

### The HTMX lines are repeated, not shared with `agents/django`

Five short lines are the same in both rules. A third unit for them would need a function that both kinds of app have, and a component has one function.

### `browser-extension` does not repeat `typescript`

An extension gets both rules. What `typescript.md` says about fakes and about isolating platform APIs is general; the new rule names the folders.

### `fastapi.md`

```markdown
# FastAPI

Shared, and managed by frip: don't edit this file here.

HTML rendered by the server, with Jinja2 and HTMX. No SPA, no Node, no JavaScript build.

- Routes stay thin: parse, call the domain, choose a template. They are the only code that knows HTTP.
- The domain raises plain exceptions; routes turn them into status codes.
- `create_app(...)` takes its settings, such as the database's path. No app or connection at import.
- The database connection, the clock and the random generator are dependencies, made in one module. Nothing else calls `datetime.now()` or `random`.
- `pydantic` for models. Parse input into them at the edge.

### HTMX

- Routes return HTML fragments to swap, not JSON. The `HX-Request` header chooses between fragment and page.
- Fragment templates start with `_`.
- Every write is a form or an `hx-*` request, with a plain-form fallback where it costs nothing.
- An `id` appears once in an answer, also with fragments swapped out of band.
- Handwritten JavaScript only enhances what the server sends.

### Assets

- Vendor them all, HTMX and fonts included, with their licences. A page loads nothing from another host.

### Data

- SQL is in one module: SQL in, models out. It decides nothing and opens no transaction; the domain does, one for each operation.
- Migrations are append-only. Never edit one that was merged; add one.

### Access

- An app without a login binds to `127.0.0.1` only. Ask before it listens anywhere else.
- Files are served only from the folders the settings allow, checked at each request.

### Tests

- `TestClient` on `create_app(...)`, with a database of its own; pin the clock and the random generator with `dependency_overrides`.
```

### `browser-extension.md`

```markdown
# Browser extensions

Shared, and managed by frip: don't edit this file here.

WXT, Svelte and strict TypeScript. Firefox first; the Chrome build must keep working.

- `src/core/`: the domain and its ports, in plain TypeScript. It imports no Svelte and no `browser.*`.
- `src/platform/`: the only code that calls `browser.*`.
- `src/entrypoints/`: mounts and wires; no behaviour.
- `src/messaging/`: typed messages between the contexts. `src/manifest/`: the permissions and identity the extension declares.
- A server is called only from the extension's own pages or its background, never from a content script.
- Every port has an in-memory fake, which the tests use. ESLint checks the imports.

### Permissions

- As few as possible; the ceiling is in `AGENTS.md`. Justify a new one in its proposal first.
- Never `<all_urls>`. Prefer `activeTab`, and optional hosts asked for when they are needed.
- On Firefox a declared host permission is not granted at install: check it at run time, and ask from a user gesture.
- Pin the extension's id. Read its origin at run time with `runtime.getURL("")`; Firefox makes a new one for each installation.

### Privacy

- What the user selects or writes leaves the browser only for a place they chose, when they ask.
- Keys stay in `storage.local`: never synced, logged or shown again.
- Never log page content.

### Tests

- Test what the user sees, with accessible names.
- `make qa` builds for both browsers.
- Before a pull request is done, someone tries it in a real Firefox. If you can't, say so in the pull request.
```

## Risks / Trade-offs

- [A repository's code does not follow a rule yet, such as the place of a folder] → its pull request says so, and its own `AGENTS.md` wins where it differs.
- [`status` says nothing about a FastAPI app that has not declared its function] → its function shows as `unknown` in `frip status`, and the user guide says how to list those.

## Migration Plan

1. Merge this, install the new frip, then run `frip adopt agents fastapi --pr` and `frip adopt agents browser-extension --pr` here.
2. music-tools: declare `fastapi-app`, then `frip setup agents --pr`.
3. anklipper and nutrisho: `frip setup agents --pr`.
4. In each, cut from `AGENTS.md` what the rule says, on the same branch.
