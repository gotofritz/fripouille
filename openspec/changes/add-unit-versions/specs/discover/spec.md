# Spec Delta

## ADDED Requirements

### Requirement: Discover root folder
`frip discover` SHALL look at the directory given by `--root`; without `--root`, the hub's `root`; without either, the current directory. It SHALL fail with a non-zero exit status when the root does not exist or is not a directory.

#### Scenario: Default root
- **WHEN** the user runs `frip discover` in `~/work` and the hub has no `root`
- **THEN** the report's `root` is `~/work` and projects are looked for below it

#### Scenario: Root from the hub
- **WHEN** the hub has `root: ~/work` and the user runs `frip discover` in another folder
- **THEN** the report's `root` is `~/work`

#### Scenario: Flag overrides the hub
- **WHEN** the hub has `root: ~/work` and the user runs `frip discover --root ~/other`
- **THEN** the report's `root` is `~/other`

#### Scenario: Root does not exist
- **WHEN** the user runs `frip discover --root ./nope` and `./nope` does not exist
- **THEN** frip exits with a non-zero status and the error names `./nope`

## REMOVED Requirements

### Requirement: Discover root
**Reason**: Replaced by "Discover root folder": the fallback after `--root` is now the hub's `root`, since the config no longer has one.
**Migration**: Run `frip init` to record the root in the hub.
