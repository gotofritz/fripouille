## REMOVED Requirements

### Requirement: Functions declared before tags
**Reason**: No repository has `function` any more.
**Migration**: Write `function: cli` as `tags: [cli]`, `django-app` as `django`, `fastapi-app` as `fastapi`, and `{}` for a function that is no tag.
