# Design

## Context

The function decides which units a component should have, and the groups in `frip status`. The code that picks units already takes a list, as a repository can have several components. Only the component itself holds a single name.

## Goals / Non-Goals

**Goals:** say everything a component is, and get the units for all of it. Keep the list as short as the units need.

**Non-Goals:** a vocabulary that describes apps. Tags with values, aliases or tags that imply others.

## Decisions

### A tag needs a unit

A tag that decides nothing is only something to keep right. `spa`, `library`, `rest-server` and `github-settings` go, and so does `unknown`: no tags says the same. A test compares the list with the tables of units.

`app` stays as it is: it brings `release-swift`.

### The declared list replaces the detected tags

Adding both together would leave no way to take out a wrongly detected tag. So the list in the file is the whole truth about the component, and one without `tags` goes by detection. That is what `unknown` did.

`frip discover` writes what it finds, and `{}` where it finds nothing. So a repository without code yet gets its tags when the code comes.

### No tag implies another

`django` could bring `htmx`. But then a Django app with only an API could not refuse it, and nothing in the file would show where the rule came from. Two words are easier. The same goes for `fastapi` and `starlette`: a FastAPI app names both.

### `agents/htmx`

```markdown
# HTMX

HTML rendered by the server. No SPA, no Node, no JavaScript build.

- Answer with HTML fragments to swap, not JSON. The `HX-Request` header chooses between fragment and page.
- Fragment templates start with `_`.
- Every write is a form or an `hx-*` request, with a plain-form fallback where it costs nothing.
- An `id` appears once in an answer, also with fragments swapped out of band.
- Templates carry identity in `data-` attributes; CSS decides the look.
- Handwritten JavaScript only enhances what the server sends.

### Assets

- Vendor them all, HTMX and fonts included, with their licences. A page loads nothing from another host.
- If a font's licence forbids that, ask before linking to it.
```

It is the HTMX and Assets sections of `django.md` and `fastapi.md` put together. Two lines stay in the Django rule: that `request.htmx` makes the choice, and that the JavaScript is one file, as music-tools has several.

### `agents/starlette`

```markdown
# Starlette

- Routes stay thin: parse, call the domain, choose the response. They are the only code that knows HTTP.
- The domain raises plain exceptions; the web layer turns them into status codes.
- `create_app(...)` takes its settings, such as the database's path. No app or connection at import.
- The database connection, the clock and the random generator are made in one module and passed on. Nothing else calls `datetime.now()` or `random`.
- HTML comes from Jinja2 templates.

### Data

- SQL is in one module: SQL in, models out. It decides nothing and opens no transaction; the domain does, one for each operation.
- Migrations are append-only. Never edit one that was merged; add one.

### Access

- An app without a login binds to `127.0.0.1` only. Ask before it listens anywhere else.
- Files are served only from the folders the settings allow, checked at each request.

### Tests

- `TestClient` on `create_app(...)`, with a database, a clock and a random generator of its own.
```

And what is left of `agents/fastapi`:

```markdown
# FastAPI

What FastAPI adds to the Starlette rule.

- The database connection, the clock and the random generator are dependencies. Tests pin them with `dependency_overrides`.
- `pydantic` for models. Parse input into them at the edge.
```

### Groups by language

The groups compare Makefiles and targets that are like each other. Since the shared includes, little is left to compare, and the language is what makes targets alike. Required targets never used the function either, so that column goes.

### `function` is read for now

An older frip refuses `tags`, and a strict new one would refuse `function` and lose `synced` with it. So the files cannot change before frip, nor all at the same moment. Reading the old key costs one table of names. It goes once no repository has it.

## Risks / Trade-offs

- [A repository loses lines when `django` or `fastapi` is updated and the new tags are not there yet] → its pull request adds the tags first, and `frip status` then reports the new rules as missing.
- [More units are reported as missing on the first day] → intended: these are the rules that were not offered. `not_needed` refuses one.
- [A tag in the file goes stale] → `frip discover` shows the detected tags beside the declared ones.

## Migration Plan

1. Merge, install the new frip, and adopt `agents/htmx`, `agents/starlette`, `agents/django` and `agents/fastapi`.
2. One pull request for each repository that declares a function:

   | Repository | Tags |
   |---|---|
   | fripouille, podcast-creator, timbuktu | `cli` |
   | yarkie `tools` | `cli` |
   | miyagi | `cli`, `starlette`, `htmx` |
   | music-tools | `fastapi`, `starlette`, `htmx` |
   | crm-jobs, nutrisho `server` | `django`, `htmx` |
   | anklipper, nutrisho `extension` | `browser-extension` |
   | luthor `App` | `app` |
   | copier-python-template, gotofritz.github.io, luthor `.`, every `infra` | none (`{}`) |

3. `frip setup agents --pr`, for the rules that are missing now, then `frip update`.
4. Stop reading `function` (#116).
