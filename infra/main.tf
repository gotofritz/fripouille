# One block per repository. Another repository is another module block, and
# an import block per resource it already has (imports.tf), the first time.

module "fripouille" {
  source = "./modules/repository"

  name        = "fripouille"
  description = "Tool to synchronise repos"
  visibility  = "public"

  default_branch = "main"

  # As the repository has them today. Neither is used; turn them off when you
  # want the plan to show it.
  has_wiki     = true
  has_projects = true

  # The checks a pull request into main waits for: the job names in
  # .github/workflows/ci.yml and quality-check.yml, with the matrix filled in.
  # Rename a job there and here together, or a pull request waits for a check
  # that never reports. Terraform's own plan is not here: it runs only when
  # infra/ changes. Nor is "Build & Test (macos-latest)": it runs only after
  # merge to main, because free macOS runners can queue for a day.
  required_checks = [
    "Build & Test (ubuntu-latest)",
    "Build & Test (windows-latest)",
    "Vulnerability scan",
    "Cross-compile linux/amd64",
    "Cross-compile linux/arm64",
    "Cross-compile darwin/amd64",
    "Cross-compile darwin/arm64",
    "Cross-compile windows/amd64",
    "Cross-compile windows/arm64",
    "Lint",
    "Test Coverage",
  ]
}
