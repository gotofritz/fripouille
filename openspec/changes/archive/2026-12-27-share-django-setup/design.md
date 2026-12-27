# Design

## Context

A shared rule is for every repository, a language, or a function (`internal/strand/agents.go`). Python is too wide for this one: five other repositories are in Python and are not Django apps.

## The rule

This is the text of `.agents/rules/django.md`. Both apps work this way today, with two exceptions: two older templates in nutrisho (`navbar.html`, `nav_recipe.html`) lack the `_`, and crm-jobs is written for SQLite only: its settings name the engine, and it takes no row locks. The rule holds for what is written from now on.

```markdown
# Django

Shared, and managed by frip: don't edit this file here.

HTML rendered by the server, with HTMX. No SPA, no Node, no JavaScript build.

- Use what Django has before adding a package: the ORM, forms, constraints, management commands.
- Views stay thin: parse, call, choose a template. Rules go in modules that know nothing about HTTP or templates.
- Models know nothing about how anything looks.
- Never edit a migration that was applied in production; add one.

### HTMX

- Views return partials to swap; `request.htmx` chooses between partial and page.
- Partial templates start with `_`.
- Templates carry identity in `data-` attributes; CSS decides the look.
- Handwritten JavaScript is one file, and only enhances what the server sends.

### Assets

- Vendor them all, HTMX and fonts included, with their licences. A page loads nothing from another host.
- If a font's licence forbids that, ask before linking to it.

### APIs

- A few JSON endpoints are plain Django views.
- Suggest Django REST Framework, and ask before adding it, when another client, such as a mobile app, needs most of the data, or when endpoints start to repeat serialising, validation, permissions or paging.

### Data

- Start on SQLite, and write for a move to PostgreSQL: the database comes from the environment, and queries go through the ORM.
- Keep what works on one database only, such as raw SQL, a pragma or a backup command, in one place that says so.
- When a write depends on what was read, do both in one `atomic()`, with `select_for_update()` on the rows. SQLite ignores the lock; PostgreSQL needs it.
- On SQLite: WAL, `synchronous=NORMAL` and `transaction_mode=IMMEDIATE`.
- Any other store, such as MongoDB or Neo4j, sits behind a module of its own. Views, forms and templates don't know which store answers.

### Tests

- `pytest-django`; functions, never `django.test.TestCase`.
```

## Decisions

- **A function, not a language.** Units already go by function (`cli`), so this is one more row in two tables. Detecting frameworks as a third kind of thing would be a new idea for one use.
- **`django-app`, not `web-app`.** The rule is about Django. A FastAPI app must not get it.
- **`rest-server` loses its detection and stays in the list.** Its only marker was `manage.py`. Removing the name would turn existing declarations into warnings.
- **No change to what a declaration does.** crm-jobs and nutrisho declare `rest-server`, which wins over what is detected, so their files change in the pull requests that bring the rule.

- **SQLite is a start, not a rule.** The apps begin on it and move to PostgreSQL when they need to, so the rule says what keeps that move small. Other stores get one line, since no app has one yet: which of them, and how, belongs in the app's own `AGENTS.md`.

- **Django REST Framework is suggested, never added.** The rule names the signs, so that an agent brings it up at the right time and the user decides. nutrisho's clipper needs two endpoints, so it does not show them.

## Risks

- Groups in `frip status --make` go by languages and function, so between the two pull requests the apps are in different groups. That changes the report only.
- A rule that is true of two apps may not suit the third. It is changed here, or left out with `not_needed: { .: [agents/django] }`.
