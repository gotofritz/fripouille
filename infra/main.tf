# One block per repository. Another repository is another module block, and
# an import block per resource it already has (imports.tf), the first time.

module "fripouille" {
  source = "./modules/repository"

  name        = "fripouille"
  description = "Tool to synchronise repos"

  default_branch = "main"

  # As the repository has them today. Neither is used; turn them off when you
  # want the plan to show it.
  has_wiki     = true
  has_projects = true

  # The checks a pull request into main waits for, by job name, besides those of
  # the shared workflows pr-title.yml and ci-go.yml, which the module adds. Rename
  # a job there and here together, or a pull request waits for a check that never
  # reports. Terraform's own plan is not here: it runs only when infra/ or one of
  # those workflows changes.
  required_checks = [
    "Vulnerability scan",
  ]
}
