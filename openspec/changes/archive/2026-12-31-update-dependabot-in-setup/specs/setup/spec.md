## ADDED Requirements

### Requirement: Dependabot's block after a setup
When `frip setup`, for any strand, puts files on a branch and the instance has the block of `tooling/dependabot`, it SHALL work the block out for the repository as it will be on that branch, and write it in the same commit when it is different. It SHALL change nothing outside the block, and SHALL name it in the question and in the pull request's description.

#### Scenario: Another shared workflow
- **WHEN** `podcast-creator` has the block and lacks `github/retry`, which started in another repository, and the user runs `frip setup github --pr`
- **THEN** the pull request adds `retry.yml` and puts it under `exclude-paths` in the block, and after the merge `frip status` does not list `dependabot` as `behind`

#### Scenario: Block that stays the same
- **WHEN** `anklipper` has the block, up to date, and gets `agents/browser-extension`
- **THEN** the branch does not change `.github/dependabot.yml`

### Requirement: When a setup leaves the block alone
`frip setup` SHALL NOT write the block of `tooling/dependabot` again when it adds nothing else, nor in a pull request that only adds `not_needed` entries. Only `frip setup tooling` SHALL add the block to an instance without it.

#### Scenario: No block to write again
- **WHEN** a repository has no `.github/dependabot.yml` and the user runs `frip setup github`
- **THEN** the branch does not add one

#### Scenario: Nothing else to add
- **WHEN** the block is `behind` and the repository lacks no unit of the github strand, and the user runs `frip setup github`
- **THEN** frip says there is nothing to add and makes no branch

## MODIFIED Requirements

### Requirement: Merging a setup
With `--pr`, frip SHALL set a pull request to be squash-merged once the checks that the default branch requires pass, under the conditions of `frip update --pr`, only when it adds units or `not_needed` entries and nothing else: no starter, no file replaced or removed, nothing left for the user, and not `github/settings`. The block of `tooling/dependabot`, written again where it was already, SHALL NOT keep it open. Otherwise frip SHALL leave it open and say why.

#### Scenario: Only shared files
- **WHEN** a pull request only adds a unit that needs nothing else, and `main` requires the check `qa`
- **THEN** it merges by itself after `qa` succeeds

#### Scenario: Shared workflow and Dependabot's block
- **WHEN** a pull request adds `github/retry` and writes the block of `tooling/dependabot` again, and `main` requires the check `qa`
- **THEN** it merges by itself after `qa` succeeds

#### Scenario: Not needed
- **WHEN** a pull request only adds a `not_needed` entry, and `main` requires the check `qa`
- **THEN** it merges by itself after `qa` succeeds

#### Scenario: First Makefile
- **WHEN** the setup adds a first `Makefile`
- **THEN** the pull request stays open, and frip says that the `Makefile` is for the user to look at

#### Scenario: Settings
- **WHEN** the setup adds `github/settings`
- **THEN** the pull request stays open, and frip says to read its Terraform plan
