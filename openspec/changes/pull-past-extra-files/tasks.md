# Tasks

Each task starts with its failing tests.

- [ ] 1. `internal/refresh`: only changes to tracked files stop a pull; verify the scenarios "Unsaved changes" and "Untracked file"
- [ ] 2. `gitx.Puller`: an ignored file gives way, an untracked one in the way stops it with nothing changed; verify the scenarios "Ignored file in the way" and "Untracked file in the way"
- [ ] 3. Update the user guide (Copies behind GitHub, Things to know) and the Architecture section of `AGENTS.md`, and run `make qa`

Then archive the change in the same PR and mark it ready.
