# Spec Delta

## MODIFIED Requirements

### Requirement: Hub location
frip SHALL keep the hub in `hub.yml` at the top of the store. The hub is created by `frip init`; other commands SHALL NOT create it.

#### Scenario: Hub in the store
- **WHEN** the store is `~/.local/share/fripouille` and `frip discover` registers project `a`
- **THEN** `~/.local/share/fripouille/hub.yml` lists `a`, committed in the store
