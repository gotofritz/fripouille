BIN := frip

include mk/common.mk
include mk/go.mk

.PHONY: test-scripts

# adds to the shared qa
qa: test-scripts

test-scripts: ## Run the tests of the scripts in .github/scripts
	@set -e; for t in .github/scripts/test-*.sh; do echo "bash $$t"; bash "$$t"; done
