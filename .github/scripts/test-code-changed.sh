#!/usr/bin/env bash
# Tests for code-changed.sh: bash .github/scripts/test-code-changed.sh
set -euo pipefail

script="$(cd "$(dirname "$0")" && pwd)/code-changed.sh"
dir="$(mktemp -d)"
trap 'rm -rf "$dir"' EXIT
cd "$dir"
git init -q
git config user.name test
git config user.email test@example.com
git config commit.gpgsign false
mkdir -p internal
echo 'package a' > internal/a.go
git add -A && git commit -qm base
base="$(git rev-parse HEAD)"
failed=0

# check <want> <name> <file>...: commit the files on top of base and compare.
check() {
  local want="$1" name="$2" got f
  shift 2
  git reset -q --hard "$base"
  for f in "$@"; do
    mkdir -p "$(dirname "$f")"
    echo change >> "$f"
  done
  git add -A && git commit -qm change
  got="$(bash "$script" "$base")"
  if [ "$got" = "code=$want" ]; then
    echo "ok: $name"
  else
    echo "FAIL: $name: want code=$want, got $got"
    failed=1
  fi
}

check false "user guide" docs/user-guide.md
check false "several documents" README.md AGENTS.md LICENSE openspec/specs/a/spec.md infra/main.tf .claude/settings.json .agents/x
check true "Go file" internal/a.go
check true "document and Go file" docs/user-guide.md internal/a.go
check true "shared makefile" mk/go.mk
check true "workflow" .github/workflows/ci-go.yml
check true "test data in Markdown" internal/testdata/sample.md
check true "hook that a Go test runs" .claude/hooks/check-shared-files.sh
check true "unknown file" something.new

# A Go file moved into docs/ is a change to the code.
git reset -q --hard "$base"
mkdir docs && git mv internal/a.go docs/a.go && git commit -qm move
if [ "$(bash "$script" "$base")" = "code=true" ]; then echo "ok: moved Go file"; else echo "FAIL: moved Go file"; failed=1; fi

# Nothing to compare with: run everything.
for b in "" 0000000000000000000000000000000000000000; do
  if [ "$(bash "$script" "$b")" = "code=true" ]; then echo "ok: base '$b'"; else echo "FAIL: base '$b'"; failed=1; fi
done

exit "$failed"
