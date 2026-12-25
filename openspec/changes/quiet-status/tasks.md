# Tasks

Every task is test first (`red -> green -> refactor`, see the `tdd`
skill).

## 1. Report

- [ ] 1.1 List projects without `.fripouille.yml` as `new` and hub instances whose folder is gone as `missing`; verify the New repositories listed and Instance folder gone scenarios
- [ ] 1.2 Add `Summarize`: components with strand names, issues, and `by_strand` paths with `in` only; verify the Default report, Issues and Short by_strand scenarios and a golden file
- [ ] 1.3 Add `--verbose`, keeping today's report (plus `new` and `missing`) as its golden file; verify the Verbose report scenario

## 2. Docs and integration

- [ ] 2.1 Update the README Status section and the glossary if needed
- [ ] 2.2 Run `make qa`, then archive the change
