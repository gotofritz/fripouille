# GitHub settings

The repository's settings on GitHub, kept as Terraform. Change a setting here,
not on GitHub. `main.tf` has one `module` block per repository; the house rules
are in `modules/repository/`:

- `main` is the default branch, and changes only through a pull request whose
  checks pass
- squash merges only, and a branch is deleted once merged
- no `claude/…` branches: creating one or pushing to one is refused, deleting
  one is allowed. `.claude/hooks/check-branch-name.sh` enforces the same rule
  locally

Copied from `terraform/github/` in [griot](https://github.com/gotofritz/griot).

## Apply

The `Terraform` workflow (`.github/workflows/terraform.yml`) does it: a pull
request that changes `infra/` gets a plan in its run summary, and the merge to
`main` applies it.

### One-time setup

1. **HCP Terraform.** In your organization, create a workspace for this
   repository (CLI-driven) and set its execution mode to **Local**: HCP then
   only stores the state. Do not reuse another repository's workspace, or the
   plan will want to destroy that repository's settings.
2. **Repository variables and secrets** (Settings, Secrets and variables,
   Actions):

   | Name | Kind | What |
   | --- | --- | --- |
   | `TF_CLOUD_ORGANIZATION` | variable | the HCP Terraform organization |
   | `TF_WORKSPACE` | variable | this repository's workspace |
   | `TF_API_TOKEN` | secret | an HCP Terraform user or team token; an organization token cannot save state, so the apply would fail |
   | `TF_GITHUB_TOKEN` | secret | a fine-grained GitHub token for this repository only, with *Administration: read and write* |

   The built-in `GITHUB_TOKEN` cannot change settings or rulesets. The GitHub
   token expires: put its date in a reminder.
3. Re-run the `Terraform` workflow on the pull request and read its plan. The
   merge applies it.

To plan by hand, with the same state:

```bash
cd infra
export GITHUB_TOKEN=$(gh auth token) TF_CLOUD_ORGANIZATION=<org> TF_WORKSPACE=<workspace>
terraform login
terraform init
terraform plan
```

After the first apply nobody, the owner included, pushes to `main` directly.

## What it does not cover

Terraform leaves these as they are: Actions permissions, secrets and variables;
Dependabot alerts; secret scanning; environments, webhooks, deploy keys,
collaborators and Pages; labels (`main.tf` sets none).
