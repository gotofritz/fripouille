# status Delta

## ADDED Requirements

### Requirement: Files that do not stop a pull
An untracked file that GitHub's branch does not have SHALL NOT stop `frip status --pull`. An ignored file SHALL NOT stop it either, and SHALL be replaced when GitHub's branch has one of the same name.

#### Scenario: Untracked file
- **WHEN** `griot` is behind, and has a `todo.txt` that git does not track and GitHub does not have
- **THEN** `griot` is pulled, and `todo.txt` is as it was

## MODIFIED Requirements

### Requirement: Copies that --pull leaves alone
`frip status --pull` SHALL NOT change a copy that is behind when it has unsaved changes (tracked files that are modified or staged), when its default branch has commits that GitHub does not, when another branch or no branch is checked out, or when pulling would overwrite an untracked file that is not ignored. For each it SHALL write a warning with the name and the reason, report the copy as it is, and go on with the others. The exit status SHALL NOT change.

#### Scenario: Unsaved changes
- **WHEN** `luthor` is behind and has a modified file
- **THEN** a warning says that `luthor` was not pulled because it has unsaved changes, no file or ref of it changes, and it is reported as behind

#### Scenario: Unsaved changes in a current copy
- **WHEN** `luthor` has a modified file and is not behind
- **THEN** there is no warning about it

#### Scenario: Another branch
- **WHEN** `griot` is behind, on `fix/typo`, with nothing unsaved
- **THEN** a warning names `fix/typo`, `griot` stays on it, and its `main` does not move

#### Scenario: Both have new commits
- **WHEN** `anklipper`'s `main` has a commit that was never pushed, and GitHub's has a newer one
- **THEN** a warning says so, and `main` stays where it was

#### Scenario: Ignored file in the way
- **WHEN** GitHub's `main` adds `.env.example`, and the copy has an ignored file of that name
- **THEN** the copy is pulled, and the file is the one from GitHub

#### Scenario: Untracked file in the way
- **WHEN** GitHub's `main` adds `todo.txt`, and the copy has an untracked file of that name
- **THEN** the file keeps its content, no other file changes, and a warning names it

#### Scenario: One fails
- **WHEN** GitHub refuses the fetch of `a`, and `b` is behind too
- **THEN** a warning names `a`, and `b` is pulled
