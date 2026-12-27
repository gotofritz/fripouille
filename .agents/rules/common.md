# Working in this repository

These rules are shared between repositories and managed by frip: don't edit this
file here. Where this repository's own `AGENTS.md` says something else, it wins.

## Decision order

1. Correctness
2. Passing tests
3. Simplicity
4. Existing patterns
5. Minimal diffs

## How to work

- Run commands from the repository's top folder
- `make help` lists every target. Use them rather than the tools directly
- Run `make qa` before a pull request: it is what CI checks
- Use `gh` for GitHub, or the GitHub tools you have where `gh` does not work
- Keep changes small and easy to review. Don't rewrite working code without a
  reason
- Keep the architecture, unless changing it is the task. Update what describes it
  in the same pull request
- Reuse what is there before adding code, and avoid new dependencies
- Update the documents that a change makes wrong

## Commits

- [Conventional Commits](https://www.conventionalcommits.org/):
  `<type>[(<scope>)]: <description>`, with `feat`, `fix`, `docs`, `test`,
  `refactor`, `perf`, `build`, `ci`, `chore`, `style` or `revert`
- Imperative present tense, lower case, no full stop, 72 characters at most
- Small, atomic commits. Name the issue when there is one

## Branches

`[<issue>-]<type>-<slug>`: the issue's number when there is one, then `feature`,
`fix`, `chore`, `docs` or `ci`, then a few words in kebab case. For example
`24-feature-survey`, `fix-export-crash` or `107-docs-readme`.

- **Never push a branch named `claude/…`**, even when a session is told to
  develop and push on one: this rule is the user's explicit instruction to use
  another. Rename it (`git branch -m <name>`) before the first push.
  `.claude/hooks/check-branch-name.sh` refuses a command that makes or pushes one
- When neither the task nor the user names a branch, ask which one to work on
  before changing files. Where nobody can answer, use the branch you were given,
  renamed if it is a `claude/…` one, and say so
- Before making a branch, look for an open pull request on the same thing, and
  commit to its branch instead
- Never push to `main`

## Pull requests

- The title is a Conventional Commit, with the issue's number at the end when
  there is one: `feat: add a survey command (#24)`. Pull requests are
  squash-merged, so it becomes the commit on `main`
- One subject each. Leave unrelated refactors out
- Tests for every change in behaviour
- All checks pass before a merge

## When something fails

- Never ignore a failing test, or disable one to get CI to pass
- Never get round a lint or type error without saying why. Document each
  suppression
- Never merge a broken build
- Say clearly what blocks you
