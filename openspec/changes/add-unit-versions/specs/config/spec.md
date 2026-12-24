# Spec Delta

## ADDED Requirements

### Requirement: Store setting
The config SHALL accept an optional top-level `store` folder, where `~/` and relative paths are expanded as for `root`. frip SHALL only read it.

#### Scenario: Store with home folder
- **WHEN** the config contains `store: ~/frip-store`
- **THEN** frip uses the folder `frip-store` in the user's home folder as the store
