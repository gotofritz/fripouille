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
