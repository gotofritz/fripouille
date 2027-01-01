# Tags in place of functions

## Why

A component has one function today, such as `cli` or `django-app`, and that is too little:

- An app can be several things. miyagi is a command line and a web app, and has to choose.
- So it is often not declared: miyagi, music-tools and yarkie say `unknown`. They are never offered the rules that would fit them, such as those for command lines or FastAPI.
- The names mix what an app is for (`rest-server`) and what it is built with (`django-app`).
- `spa`, `library`, `rest-server` and `github-settings` decide nothing: no unit is for them.

## What Changes

- **A component has tags, as many as fit**, in `.fripouille.yml`:

  ```yaml
  components:
    .: {tags: [cli, htmx]}
    infra: {}              # nothing declared: frip goes by the files
  ```

- **Seven tags**: `app`, `browser-extension`, `cli`, `django`, `fastapi`, `htmx`, `starlette`. frip knows a tag only when a unit is for it, so the list grows with the units. An unknown one gives a warning, and the others still count.
- **A component gets the units of every tag it has.** frip detects what the files show, and a declared list replaces that.
- **A new unit, `agents/htmx`**: what the Django and FastAPI rules both say about HTMX and vendored assets today. Those two keep what is their own.
- **A new unit, `agents/starlette`**: most of the FastAPI rule, which holds for any Starlette app. The FastAPI rule keeps what FastAPI adds. miyagi runs on Starlette, and events-calendar is planned on it.
- **BREAKING: `frip status` and `frip discover` report `tags`** in place of `function`, and `frip status` compares components by language only. With tags, almost every component would be a group of its own.
- **`function` is still read**, with a line that says to change it, so that no repository loses its entries in between.

Not part of this:

- Tags in `pyproject.toml` or `package.json`. `go.mod` has no place for them, and the keywords of the others are published with the package.
- Detecting more, such as FastAPI from the dependencies. frip looks at file names only, and declaring a tag is one word.
- New rules for kinds of apps, such as REST APIs (#114). Each brings its tag.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `stack`: detected, declared and known tags; `function` read as tags.
- `discover`: tags in the report, the new instance file and its pull request.
- `status`: tags in the report, groups by language.
- `strand-agents`: the units `htmx` and `starlette`, and units by tag.
- `strand-github`, `strand-tooling`: units by tag.
- `strand-make`: required targets by language, compared by language.
- `versions`: wording only.

## Impact

- `internal/stack`, `instance`, `report`, `scan`, `strand`, `status`, `setup` and `cli`: a list where there was one name.
- `.agents/rules/htmx.md` and `starlette.md`, and the sections it replaces in `django.md` and `fastapi.md`.
- The user guide, the glossary (**tag** in place of **function**, **group**) and the Architecture section.
- The `.fripouille.yml` of 13 repositories, each in a small pull request after the merge.
- Scripts that read `function` from the reports: the two `yq` lines in the user guide.
- #18 has no reason left: unit keys no longer hold the function.
- `frip new` (#17) takes tags after the language, so this comes first.
