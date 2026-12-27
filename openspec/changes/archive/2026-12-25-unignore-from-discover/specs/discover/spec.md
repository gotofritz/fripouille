# Spec Delta

## ADDED Requirements

### Requirement: Ignored current folder
When the working folder, or a folder above it, matches an entry of the hub's `ignored` list, `frip discover` SHALL first say so on standard error, naming the entry. On a terminal it SHALL ask whether to remove that entry, saying when the entry has wildcards that everything else it matches will be found again too. A yes SHALL remove the entry, commit the hub in the store with the run's other changes, and let the scan find the folder; a no or an empty answer SHALL change nothing.

#### Scenario: Ignored by mistake
- **WHEN** `ignored` has `~/work/anklipper` and the user runs `frip discover` on a terminal in `~/work/anklipper` and answers yes
- **THEN** the entry is removed from the hub in a store commit, and `anklipper` is reported as new and offered for registration

#### Scenario: Keep ignoring
- **WHEN** the same, and the user answers no
- **THEN** the hub is unchanged and `anklipper` is not reported

#### Scenario: Wildcard entry
- **WHEN** `ignored` has `~/work/old-*` and the user runs `frip discover` in `~/work/old-api`
- **THEN** the question names `~/work/old-*` and says the other folders it matches will be found again too

### Requirement: Ignored current folder without a terminal
Without a terminal, `frip discover` run in an ignored folder SHALL only name the matching entry on standard error, with a hint to run `frip discover` there on a terminal, and SHALL NOT change the hub.

#### Scenario: Without a terminal
- **WHEN** the user runs `frip discover | less` in an ignored folder
- **THEN** standard error names the ignored entry with a hint, and the hub is unchanged
