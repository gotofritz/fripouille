# Spec Delta

## MODIFIED Requirements

### Requirement: New tokens
frip SHALL create an HCP Terraform user token named after the repository, valid 360 days, for `TF_API_TOKEN`. For `TF_GITHUB_TOKEN` it SHALL open GitHub's form for a fine-grained token, and print its link, with the name, owner, an expiry of 360 days and write access to Administration filled in, say which repository to choose, and let `gh` ask for the token. It SHALL print the date the new tokens expire.

#### Scenario: GitHub token
- **WHEN** frip reaches this step for `gotofritz/miyagi`
- **THEN** the link has `administration=write`, `target_name=gotofritz` and `expires_in=360`, and the text says to choose only `miyagi`

#### Scenario: No browser
- **WHEN** the form cannot be opened
- **THEN** the printed link is enough to go on
