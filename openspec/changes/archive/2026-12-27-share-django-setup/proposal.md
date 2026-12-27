# Share the Django setup

## Why

The user builds every Django app the same way: templates and HTMX rendered by the server, plain views, a database that starts as SQLite and later moves to PostgreSQL, no JavaScript build. crm-jobs and nutrisho each say so in their own `AGENTS.md`, in different words and each with parts the other lacks. When the agents strand was made, Django was left out because only one or two repositories used it. It is the user's standard for the next apps as well, so a new one should start with it.

frip also has the wrong name for these projects. It calls anything with a `manage.py` a `rest-server`, and neither app is one: they answer with HTML.

## What Changes

- A new unit, `agents/django`: the rule `.agents/rules/django.md`, with the text in [design.md](design.md).
- A new function, `django-app`, detected from `manage.py`. An instance should have the unit when one of its components has that function.
- `rest-server` stays as a function to declare, and is no longer detected from any file.

After the merge, crm-jobs and nutrisho each get a pull request with the rule, their function declared as `django-app`, and an `AGENTS.md` without what the rule now says.

Not part of this:

- A shared `settings.py`, `Makefile` part or `app.js`. The two apps differ there, and frip compares files, not parts of them.
- FastAPI with HTMX, as in music-tools: another framework, and one repository.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `stack`: the function `django-app`, and what `manage.py` means.
- `strand-agents`: the unit `django`, and which repositories should have it.

## Impact

- `internal/stack` and `internal/strand/agents.go`: one row each, with tests.
- `.agents/rules/django.md` here, where the shared rules start. fripouille does not import it.
- User guide and glossary: the function and the unit.
- A repository that declares `rest-server` for a Django app keeps that function until its `.fripouille.yml` says otherwise.
