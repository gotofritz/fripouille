## ADDED Requirements

### Requirement: Ignored folders are not instances
When frip adds a folder to `ignored`, it SHALL remove any instance at that path from the hub, in the same commit of the store.

#### Scenario: Ignored in discover
- **WHEN** the hub has instance `docs`, its `.fripouille.yml` was deleted, and the user answers "ignore" for it in `frip discover`
- **THEN** the hub has no instance `docs`, and `ignored` has its path
