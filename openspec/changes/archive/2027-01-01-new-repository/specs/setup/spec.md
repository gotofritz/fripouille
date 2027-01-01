## ADDED Requirements

### Requirement: Setup of every strand
`frip setup` without a strand SHALL add what the instance is missing of every strand, as setting up each of them would, in one commit on the branch `frip/setup`, with one list and one question. With `--pr` it SHALL open one pull request for each repository, from a branch `frip/setup-<date>-<n>`, which merges by itself only under the conditions of "Merging a setup". It SHALL refuse `--component`, `--org`, `--workspace` and `--renew`.

#### Scenario: New to frip
- **WHEN** a Go instance has only code, the store has every unit, and the user runs `frip setup` and agrees
- **THEN** the branch `frip/setup` has one commit with the units of all strands, recorded under `synced`, and `frip status` reports only `github/settings` as missing once it is merged

#### Scenario: One strand is complete
- **WHEN** the instance lacks units of make only
- **THEN** the commit has those, and nothing of the other strands changes

#### Scenario: Flag for one strand
- **WHEN** the user runs `frip setup --component ui` or `frip setup --renew`
- **THEN** frip exits with a non-zero status, names the command that takes the flag and changes nothing

### Requirement: Units left out of every strand
`frip setup` without a strand SHALL leave out units that need something on GitHub to work, and name the command for them.

#### Scenario: Settings left out
- **WHEN** the instance lacks `github/settings`
- **THEN** frip asks for no HCP Terraform login, and says to run `frip setup github`

### Requirement: Units that other units call for
When a unit that frip adds to a repository makes another one missing, as a workflow with a job on macOS does with `github/retry`, frip SHALL add that one in the same commit, unless it is declared as not needed.

#### Scenario: Job on macOS
- **WHEN** the store has `github/release-go`, whose workflow has a job on macOS, and `github/retry`, and a Go command line has neither
- **THEN** setting up the strand or making the repository adds both
