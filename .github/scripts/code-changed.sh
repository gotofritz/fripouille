#!/usr/bin/env bash
# code-changed.sh <base commit> [go]: prints `code=false` when the commits since
# <base> touch only files that no Go check reads, else `code=true`. The
# shared ci-go.yml calls it, and ci.yml and quality-check.yml until they go.
#
# The list below is what is safe to skip: a path that is not on it runs
# everything. So does a base that is missing or unknown.
set -euo pipefail

safe='^(docs/|openspec/|infra/|\.claude/(skills/|settings\.json$)|\.agents/|LICENSE$|[^/]+\.md$)'

base="${1:-}"
if [ -z "$base" ] || ! git cat-file -e "$base^{commit}" 2>/dev/null; then
  echo "code=true"
  exit 0
fi

# --no-renames: a file moved out of the code still counts as a change to it.
files="$(git diff --name-only --no-renames "$base" HEAD)"
if grep -qvE "$safe" <<<"$files"; then
  echo "code=true"
else
  echo "code=false"
fi
