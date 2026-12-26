# hub Delta

## ADDED Requirements

### Requirement: Instances that wait
While an instance waits for the pull request that adds its `.fripouille.yml`, its entry in the hub SHALL also hold the address of that pull request, as `pull`.

#### Scenario: Waiting instance
- **WHEN** `frip discover --pr` opens `https://github.com/me/b/pull/1` for `b`
- **THEN** the hub's instance `b` has its `path`, its `github` and that address as `pull`
