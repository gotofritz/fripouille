## 1. The text

- [x] 1.1 In `internal/strand`, test and write the function that puts imports below the first run: several, list style, CRLF, an example further down, no run
- [x] 1.2 Give it to the planner through an optional interface of a strand

## 2. The plan

- [x] 2.1 In `internal/add`, test and change `wiringStarters`: the file is changed, nothing is left for the user, and a file without imports or a link is left alone with the lines printed
- [x] 2.2 Test and add the line `adds … to AGENTS.md` to the plan's words, and the hint about repeated text to the description
- [x] 2.3 Test that such a pull request may merge by itself, and that a missing hook still keeps it open

## 3. Documents and checks

- [x] 3.1 Update `docs/user-guide.md` (Units that are missing, pull requests that stay open, `AGENTS.md`), and the architecture in `AGENTS.md`
- [x] 3.2 Try it with a real binary on scratch copies of repositories that lack a rule
- [x] 3.3 Check that every scenario has a test, and run `make qa`
- [x] 3.4 Archive the change
