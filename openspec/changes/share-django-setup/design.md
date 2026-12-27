# Design

## Context

A shared rule is for every repository, a language, or a function (`internal/strand/agents.go`). Python is too wide for this one: five other repositories are in Python and are not Django apps.

## The rule

This is the text of `.agents/rules/django.md`. Both apps work this way today, apart from two older templates in nutrisho (`navbar.html`, `nav_recipe.html`) without the `_`.

```markdown
# Django

Shared, and managed by frip: don't edit this file here.

HTML rendered by the server, with HTMX, over SQLite. No SPA, no Node, no JavaScript build.

- Use what Django has before adding a package: the ORM, forms, constraints, management commands.
- Views stay thin: parse, call, choose a template. Rules go in modules that know nothing about HTTP or templates.
- Models know nothing about how anything looks.
- Never edit a migration that was applied in production; add one.

### HTMX

- Vendor it; load nothing from another host.
- Views return partials to swap; `request.htmx` chooses between partial and page.
- Partial templates start with `_`.
- Templates carry identity in `data-` attributes; CSS decides the look.
- Handwritten JavaScript is one file, and only enhances what the server sends.

### SQLite

- WAL, `synchronous=NORMAL` and `transaction_mode=IMMEDIATE`.
- Read and write inside one `atomic()` when a write depends on what was read.

### Tests

- `pytest-django`; functions, never `django.test.TestCase`.
```

## Decisions

- **A function, not a language.** Units already go by function (`cli`), so this is one more row in two tables. Detecting frameworks as a third kind of thing would be a new idea for one use.
- **`django-app`, not `web-app`.** The rule is about Django. A FastAPI app must not get it.
- **`rest-server` loses its detection and stays in the list.** Its only marker was `manage.py`. Removing the name would turn existing declarations into warnings.
- **No change to what a declaration does.** crm-jobs and nutrisho declare `rest-server`, which wins over what is detected, so their files change in the pull requests that bring the rule.

## Risks

- Groups in `frip status --make` go by languages and function, so between the two pull requests the apps are in different groups. That changes the report only.
- A rule that is true of two apps may not suit the third. It is changed here, or left out with `not_needed: { .: [agents/django] }`.
