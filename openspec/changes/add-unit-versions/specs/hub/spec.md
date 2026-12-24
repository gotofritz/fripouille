# Spec Delta

## MODIFIED Requirements

### Requirement: Hub location
frip SHALL keep the hub in `hub.yml` at the top of the store. A missing hub SHALL be treated as empty and created on the first write. When the store has no `hub.yml` and one exists next to the config file (where earlier versions of frip kept it), frip SHALL move it into the store on its first write, commit it, and say so on standard error.

#### Scenario: First run
- **WHEN** no `hub.yml` exists and `frip discover` registers project `a`
- **THEN** `hub.yml` is created in the store and lists `a`

#### Scenario: Hub from an earlier version
- **WHEN** `~/.config/fripouille/hub.yml` exists, the store has no `hub.yml`, and the user runs `frip discover`
- **THEN** the hub's content is in the store's `hub.yml`, committed, `~/.config/fripouille/hub.yml` no longer exists, and a message says it was moved
