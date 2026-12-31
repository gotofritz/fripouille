# Design

## Context

What the repositories have today:

| | Have it | Notes |
|---|---|---|
| `CONTRIBUTING.md` | fripouille, timbuktu | nearly the same; one-time setup and commit messages |
| Licence | 11 of 15 | nine MIT, two 0BSD (`miyagi`, `nutrisho`); the blog's names another author |
| No licence | `events-calendar`, `luthor`, `music-tools`, `podcast-creator` | |
| `docs/user-guide.md` | fripouille, miyagi, music-tools, podcast-creator, timbuktu | luthor has `docs/guide.md` |
| `docs/developer-guide.md` | anklipper, fripouille, nutrisho, podcast-creator | fripouille's is a placeholder |
| Changelog | `CHANGELOG.md` for Python and extensions, written by `make release`; the text of the GitHub release for Go and Swift | |

frip has two ways to share a file: a unit with versions, which is the same everywhere, and a starter, which is written once.

## Goals / Non-Goals

**Goals:** a stranger who opens a repository finds what it does, how to use it, how to work on it, and what a pull request has to say.

**Non-Goals:** judging a text. Generating one with a model.

## Decisions

### Shared text is a unit, a repository's own text is a document

`CONTRIBUTING.md` can be the same everywhere once the setup steps, which differ, are in the developer guide. So it is a unit, and an improvement reaches every repository.

A README or a guide differs in every line. Versions of it would show every repository as `modified`. frip only checks that it is there and what it links to.

Alternative: a marked block with the links in each README. The markers of today's blocks are `#` lines, which are headings in Markdown, and a block can't cope with links that differ (`CHANGELOG.md` or the releases page).

### The text of `CONTRIBUTING.md`

GitHub links to it above the form for a new pull request. Its first version:

```markdown
# Contributing

Thank you for helping. This is one person's project, so please make it easy to
see why a change is worth having.

## Start with the problem

Open an issue before you write any code, and say:

- what you were trying to do
- what happened, and what you expected
- how often it gets in your way, and what you do about it now

Leave the solution for later, or offer it as an idea. Wait for an answer: it saves
you from writing something that does not fit. A typo or a broken link needs no
issue.

## The pull request

- Start the description with the problem, in your own words, and link the
  issue. A list of what changed is not enough. A pull request that does not say
  why may be closed.
- Solve one problem, and leave everything else as it is.
- Where there is an `openspec/` folder, a change in what the project does starts as
  an [OpenSpec](https://github.com/Fission-AI/OpenSpec) proposal. Once the issue has an
  answer, open a draft pull request with the proposal only, in
  `openspec/changes/`, and wait for a yes before you write code. A fix that brings
  back what `openspec/specs/` already says needs no proposal.
- Say how you checked that it works. A change in behaviour comes with a test
  that failed before it.
- Give it a title in the form of [Conventional
  Commits](https://www.conventionalcommits.org), such as `fix: keep the
  order of a list`. A check looks at it.
- Run `make qa` first, where there is one.

The [developer guide](docs/developer-guide.md), where there is one, says how to
set the project up and how it is built.

## Licence

What you send is published under the repository's [licence](LICENSE).
```

It names no repository. `miyagi` and `nutrisho` have `LICENSE.md`: renaming it is part of their setup, by hand.

### A licence is given, never replaced

`docs/license` is fripouille's `LICENSE` (MIT, 2026). A repository with any licence file of its own does not lack the unit, is not reported, and is left alone by `setup`, unlike every other file that is not recorded. Replacing one would change the terms others got the code under, and the blog's has to keep its author's name.

The file is `LICENSE`, as in nine repositories, and not `LICENCE`.

### Documents reuse the keys of required targets

`make/test` can already be under `not_needed`. The documents get keys in the same way, `docs/readme` and so on, so a repository can do without one and nothing new is needed in `.fripouille.yml`. What differs is how frip knows that one is there: a file for three of them, a line in the README for two.

They depend on whether a repository has code, meaning a component in a language other than Terraform, and not on its function, which is `unknown` for several, `yarkie` and `miyagi` among them.

### What counts as a screenshot

An image whose address is a file in the repository. Badges come from another host, and five READMEs have only those. frip cannot tell what is in the picture: luthor's icon counts as one. A command-line tool can show its terminal.

### Links are looked for as text

As with `AGENTS.md`: a line of the README with a link to `docs/user-guide.md`, in Markdown or HTML, is enough. A link is asked for only when the document is there, so a missing guide is one issue and not two.

For the changelog, a link to a `CHANGELOG.md` in any folder or to the releases page will do, since `nutrisho` has two changelogs. The starter links to `CHANGELOG.md` if there is one at the top and to `../../releases` otherwise, which GitHub resolves for any repository.

### Starters

`README.md` has the title, a comment asking for one short paragraph, a comment with the line for a screenshot, and the links to what the repository will have. The guides have their headings: Install, First steps and Everyday tasks for the user; Set up, Layout, Checks and Release for the developer. As with every starter, the pull request stays open for the user to write the text.

An empty guide is worse than none, so the starter says at the top that it is one, and `frip status` reports the document as not written until that line is gone.

## Risks / Trade-offs

- [Every repository gets an open pull request] → The setup is run once, and most of the work is writing. Do `yarkie` first.
- [`frip setup docs` replaces timbuktu's `CONTRIBUTING.md`] → Its setup steps move to a developer guide first. The pull request shows what is lost and does not merge by itself.
- [timbuktu's evaluation is labelled against its README and user guide] → Its README is cut down in a pull request that also corrects the labels.

## Migration Plan

1. Merge, install, `frip adopt docs/contributing docs/license` and `frip adopt agents common` (its hook now knows both units) in fripouille.
2. `frip setup docs --pr` in the root. It gives every repository `CONTRIBUTING.md`, and starts what is missing.
3. One pull request for each repository with the README in its new shape and its long parts moved to the guides, `yarkie` first.

## Open Questions

- Do the four repositories without a licence get MIT? The proposal says so.
