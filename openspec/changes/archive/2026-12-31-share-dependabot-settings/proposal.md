# Share the Dependabot settings

## Why

Six of 15 repositories have a `.github/dependabot.yml`, each a little different, and nine get no pull requests for newer dependencies at all (#47). A copy is not enough, because Dependabot does not know which files come from frip: it has already changed `pr-title.yml` in two repositories. With all 15 covered, one new version of `actions/checkout` would mean 15 pull requests for the same shared workflow, and 15 copies that frip then calls `modified`.

## What Changes

- **A block in `.github/dependabot.yml` that frip works out for each repository**, instead of one text for all:

  ```yaml
  version: 2
  updates:
    # frip:begin tooling/dependabot
    - package-ecosystem: uv
      directory: /server
      schedule: { interval: weekly }
      commit-message: { prefix: chore, include: scope }
      groups:
        uv-minor-patch: { update-types: [minor, patch] }
    - package-ecosystem: github-actions
      directory: /
      schedule: { interval: weekly }
      commit-message: { prefix: ci, include: scope }
      groups:
        actions-minor-patch: { update-types: [minor, patch] }
      exclude-paths:
        - .github/workflows/audit-python.yml
        - .github/workflows/pr-title.yml
        - .github/workflows/terraform.yml
    # frip:end tooling/dependabot
  ```

- It has an entry for each language, in the folder of its component, and one each for GitHub Actions and pre-commit.
- **It leaves out what comes from frip, except in the repository where that started.** A shared workflow is bumped once, there, and reaches the others with `frip adopt` and `frip update`.
- **An entry of the repository's own wins.** For the same ecosystem and folder, frip leaves its entry out of the block. So `nutrisho` keeps its `chore(ext)` titles, and `timbuktu` its group for `modernc.org`.
- `frip setup tooling` puts the block in, `frip update` keeps it right, and `frip status` says when it is not. A new shared workflow or a new component changes the block with no list to edit.
- The file moves from the github strand to the tooling strand.

The same rules everywhere: weekly, minor and patch versions in one pull request per ecosystem, each major version in one of its own.

Not part of this:

- Merging Dependabot's pull requests by themselves.
- Versions that Dependabot cannot see, such as those in `mk/*.mk`.
- Security updates, which are a setting on GitHub.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `strand-tooling`: the computed block, what is in it, and the file.
- `strand-github`: `dependabot.yml` is no longer one of its files.
- `update`: a computed block is written again when it is out of date.

## Impact

- `internal/strand` (what the block holds, a pure function), `status`, `setup` and `update`. `adopt` refuses the unit, because it has no versions.
- The hook `check-shared-files.sh`: the block in this file is frip's too.
- The user guide, the glossary and the Architecture section.
- After the merge, the repositories: six files with entries to take out, and nine new ones.
