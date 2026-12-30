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
