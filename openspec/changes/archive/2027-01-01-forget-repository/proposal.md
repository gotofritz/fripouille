# Forget a repository

## Why

To stop managing a repository takes three steps today: delete and commit its `.fripouille.yml`, answer a question of `frip discover`, and edit the hub by hand (#39).

## What Changes

- **`frip forget` does all of it.** Run in a repository, it means that one. Elsewhere, such as in the root, it needs the name:

  ```console
  $ frip forget docs
  docs: delete /home/me/work/docs/.fripouille.yml, and ignore the folder from now on. Go ahead? [y/N] y
  forgot docs
  deleted /home/me/work/docs/.fripouille.yml: commit that when you are ready
  to take it back, restore that file with git, then run frip discover in the folder
  ```

- **`--pr`** deletes the file in a pull request instead, as the other commands do, and leaves the folder alone. It merges by itself when the checks pass.
- **`--yes`** asks nothing. Without a terminal it is required.
- **The hub changes in one commit** of the store: the entry goes, and the folder is added to the ignored list.
- **A folder that is gone** is only taken out of the hub. So this also ends the "missing" report after a repository was deleted.
- **Answering "ignore" in `frip discover`** also removes an entry the hub still has for that folder.

Not part of this:

- Deleting the shared files, such as `mk/` and the rules for agents. They go on working, and now belong to the repository.
- Archiving the repository on GitHub.
- Several names at once.

## Capabilities

### New Capabilities

- `forget`: taking a repository out of frip.

### Modified Capabilities

- `hub`: a folder is never both an instance and ignored by its own path.
- `update`, `setup`, `adopt`: an open pull request of `frip forget` counts as one of frip's.

## Impact

- A new command in `internal/cli`, and a small package for its steps. `internal/hub` and `internal/pulls` have the operations already: a pull request can delete a file.
- The user guide: "Stop managing a repository" becomes one command.
- Closes #39, which called it `frip ignore`.
