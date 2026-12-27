# Tasks

## 1. Function

- [x] 1.1 Test and add `django-app` in `internal/stack`: detected from `manage.py`, `rest-server` declared only

## 2. Unit

- [x] 2.1 Test and add the `django` row in `internal/strand/agents.go`, for the function `django-app`, with a test for each scenario
- [x] 2.2 Add `.agents/rules/django.md`, with the text in the design

## 3. Finish

- [x] 3.1 Update `docs/user-guide.md` (functions, the table of agents units) and `docs/glossary.md`
- [x] 3.2 Run `make qa`

## Workflow follow-up

- After the merge: install the new frip, then `frip adopt agents django --pr`
- crm-jobs and nutrisho: declare `django-app`, run `frip setup agents --pr`, and cut from `AGENTS.md` what the rule says
