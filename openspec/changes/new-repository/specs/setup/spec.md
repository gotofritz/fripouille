## ADDED Requirements

### Requirement: Setup of every strand
`frip setup` without a strand SHALL add what the instance is missing of every strand, as setting up each of them would, in one commit on the branch `frip/setup`, with one list and one question. With `--pr` it SHALL open one pull request for each repository, from a branch `frip/setup-<date>-<n>`. It SHALL leave out units that need something on GitHub to work, and name the command for them. It SHALL merge by itself only under the conditions of "Merging a setup".

#### Scenario: New to frip
- **WHEN** a Go instance has only code, the store has every unit, and the user runs `frip setup` and agrees
- **THEN** the branch `frip/setup` has one commit with the units of all strands, recorded under `synced`, and `frip status` reports only `github/settings` as missing once it is merged

#### Scenario: Settings left out
- **WHEN** the instance lacks `github/settings`
- **THEN** frip asks for no HCP Terraform login, and says to run `frip setup github`

#### Scenario: One strand is complete
- **WHEN** the instance lacks units of make only
- **THEN** the commit has those, and nothing of the other strands changes
