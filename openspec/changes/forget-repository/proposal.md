# Forget a repository

## Why

To stop managing a repository takes three steps today: delete and commit its `.fripouille.yml`, answer a question of `frip discover`, and edit the hub by hand (#39). For a repository that is archived on GitHub the first cannot even be pushed. But only the hub decides which repositories frip looks at, so one change there is enough.

## What Changes

- **`frip forget [<name>]`** takes a repository out of the hub and adds its folder to the ignored list, in one commit of the store:

  ```console
  $ frip forget docs
  forgot docs: ~/work/docs is ignored from now on
  nothing in the folder changed. To take it back, run frip discover there
  ```

- **Without a name** it means the repository you are in.
- **A folder that is gone** is only taken out of the hub. So this also ends the "missing" report after a repository was deleted.
- **Nothing in the repository changes**, and nothing on GitHub. It works the same for one that is archived.
- **In an ignored repository**, `status`, `setup`, `update` and `adopt` say that it is ignored and how to take it back. Today each does something else there.
- **Answering "ignore" in `frip discover`** also removes an entry the hub still has for that folder.

Not part of this:

- Deleting the shared files or `.fripouille.yml`. They do no harm, and the repository can be taken back as it was.
- Archiving the repository on GitHub, or noticing that it is archived.
- Several names at once.

## Capabilities

### New Capabilities

- `forget`: taking a repository out of frip.

### Modified Capabilities

- `hub`: a folder is never both an instance and ignored by its own path.

## Impact

- A thin command in `internal/cli`. `internal/hub` has the two operations already.
- `internal/scan`: one check where a command finds the repository it is in.
- The user guide: "Stop managing a repository" becomes one command.
- Closes #39, which called it `frip ignore`.
