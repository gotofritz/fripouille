# strand-docs Specification

## Purpose

The docs strand tells frip which documents a repository should have for the people who use it or want to change it, which of them are shared and versioned as units, and what the README has to link to.

## Requirements

### Requirement: Docs strand flag
`frip status --docs` SHALL report the docs strand. Combined with other strand flags, it SHALL report the strands named.

#### Scenario: Docs only
- **WHEN** the user runs `frip status --docs`
- **THEN** the report's `strands` is `[docs]`

### Requirement: Docs files
The docs strand SHALL include, from the instance's top folder only: `README.md`, `CONTRIBUTING.md`, `docs/user-guide.md`, `docs/developer-guide.md`, `CHANGELOG.md`, and the licence, which is a file named `LICENSE`, `LICENCE`, `COPYING` or `UNLICENSE`, in any letter case, with or without an ending such as `.md` or a suffix such as `-MIT`.

#### Scenario: Files of a repository
- **WHEN** `miyagi` has `README.md`, `LICENSE.md`, `docs/user-guide.md` and `infra/README.md`
- **THEN** the `docs` strand lists the first three

### Requirement: Docs units
The docs units SHALL be `contributing`, made of `CONTRIBUTING.md`, and `license`, made of `LICENSE`. Both SHALL be held by component `.`.

#### Scenario: Not a unit
- **WHEN** the user runs `frip adopt docs readme`
- **THEN** frip exits with a non-zero status naming the two units, and nothing changes

### Requirement: Missing docs units
`frip status` SHALL list `contributing` as missing from every instance without `CONTRIBUTING.md`, and `license` from every instance without any licence file, unless the instance declares the unit under `not_needed` or the hub has no version of it.

#### Scenario: No code yet
- **WHEN** the hub has versions of both units, and `events-calendar` has no component and neither file
- **THEN** both are listed as missing for its component `.`

#### Scenario: Licence with another name
- **WHEN** the hub has a version of `docs/license`, and `miyagi` has `LICENSE.md`
- **THEN** `license` is not listed as missing for `miyagi`

### Requirement: Licence of the repository's own
A `LICENSE` with no `synced` entry SHALL be the repository's own. `frip status` SHALL NOT raise an issue about it, and no command SHALL replace, change or record it, except `frip adopt docs license`.

#### Scenario: Another author's licence
- **WHEN** the blog has a `LICENSE` that names another author, and the user runs `frip update docs --pr`
- **THEN** its `LICENSE` is unchanged, and `.fripouille.yml` has no entry for `docs/license`

### Requirement: Required documents
Every instance SHALL be expected to have `docs/readme`, which is `README.md`. An instance with a component in a language other than Terraform SHALL also be expected to have:

- `docs/user-guide`: `docs/user-guide.md`
- `docs/developer-guide`: `docs/developer-guide.md`
- `docs/screenshot`: an image in `README.md` that is a file of the repository
- `docs/changelog`: a link in `README.md` to a `CHANGELOG.md` or to the repository's releases page

#### Scenario: Terraform only
- **WHEN** `griot` has the component `infra`, in Terraform, and no other
- **THEN** only `readme` is expected

### Requirement: Missing documents
`frip status` SHALL raise an issue naming the required documents that are not there. Without `README.md`, it SHALL name only `readme` and the guides.

#### Scenario: Badges only
- **WHEN** the images in `yarkie`'s `README.md` all come from other hosts
- **THEN** its issue names `screenshot`

#### Scenario: Changelog of a part
- **WHEN** `nutrisho`'s `README.md` links to `server/CHANGELOG.md`
- **THEN** `changelog` is not reported

### Requirement: Documents not needed
An instance SHALL be able to declare a required document under `not_needed` for component `.`, by its key. It SHALL then not be reported nor started by `frip update docs`, and the verbose report SHALL list it under `not_needed`.

#### Scenario: Nothing to show
- **WHEN** `copier-python-template` declares `not_needed: { .: [docs/screenshot] }` and its README has no image
- **THEN** it has no issue about a screenshot

### Requirement: Links in the README
`frip status` SHALL report an issue naming `README.md` and each of these that is in the instance and that it does not link to: `CONTRIBUTING.md`, the licence, `docs/user-guide.md` and `docs/developer-guide.md`. frip SHALL look for the text, and SHALL NOT change the file.

#### Scenario: One link missing
- **WHEN** a repository has all four, and its README links to all but `docs/developer-guide.md`
- **THEN** the issue names `README.md` and `docs/developer-guide.md` only

#### Scenario: Guide not there
- **WHEN** a repository has no `docs/user-guide.md` and its README has no link to one
- **THEN** the user guide is reported once, as a missing document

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
