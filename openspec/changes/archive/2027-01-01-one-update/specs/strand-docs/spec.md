## MODIFIED Requirements

### Requirement: Licence of the repository's own
A `LICENSE` with no `synced` entry SHALL be the repository's own. `frip status` SHALL NOT raise an issue about it, and no command SHALL replace, change or record it, except `frip adopt docs license`.

#### Scenario: Another author's licence
- **WHEN** the blog has a `LICENSE` that names another author, and the user runs `frip update docs --pr`
- **THEN** its `LICENSE` is unchanged, and `.fripouille.yml` has no entry for `docs/license`

### Requirement: Documents not needed
An instance SHALL be able to declare a required document under `not_needed` for component `.`, by its key. It SHALL then not be reported nor started by `frip update docs`, and the verbose report SHALL list it under `not_needed`.

#### Scenario: Nothing to show
- **WHEN** `copier-python-template` declares `not_needed: { .: [docs/screenshot] }` and its README has no image
- **THEN** it has no issue about a screenshot

### Requirement: Docs starters
`frip update docs` SHALL add a first version of each of `README.md`, `docs/user-guide.md` and `docs/developer-guide.md` that the instance is expected to have and does not. The first README SHALL have the title, a place for one short paragraph, a place for a screenshot, and links to `CONTRIBUTING.md`, the licence, the guides and the changelog, as far as the repository will have them.

#### Scenario: New project
- **WHEN** a Go repository has none of the documents and the user runs `frip update docs`
- **THEN** the new branch has all three, `CONTRIBUTING.md` and `LICENSE`, and the README links to the other four and to the releases page

### Requirement: README that is there
`frip update docs` SHALL leave a README that is there as it is and print the links to add. With `--pr`, it SHALL put them in the pull request's text and leave the pull request open.

#### Scenario: Own README
- **WHEN** `podcast-creator` has a README with no links, and the user runs `frip update docs --pr`
- **THEN** its README is unchanged, and the pull request's text has the links to add

### Requirement: Starters nobody has written
Each first version SHALL have a line saying that it is still to be written. While a line starts with that text, `frip status` SHALL report the document as not written.

#### Scenario: Guide left as it was
- **WHEN** a repository's `docs/user-guide.md` is as `frip update docs` made it
- **THEN** its issue names `docs/user-guide.md` as not written
