package strand_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/gotofritz/fripouille/internal/strand"
)

const (
	dependabotYml  = ".github/dependabot.yml"
	preCommitYml   = ".pre-commit-config.yaml"
	sharedHooks    = "repos:\n  # frip:begin tooling/pre-commit\n  - repo: https://github.com/pre-commit/pre-commit-hooks\n    rev: v6.0.0\n  # frip:end tooling/pre-commit\n"
	weeklyUV       = "- package-ecosystem: uv\n  directory: /tools\n  schedule:\n    interval: weekly\n  commit-message:\n    prefix: chore\n    include: scope\n  groups:\n    uv-minor-patch:\n      update-types: [minor, patch]\n"
	excludeActions = "  exclude-paths:\n    - .github/workflows/audit-python.yml\n    - .github/workflows/pr-title.yml\n"
)

func dependabot(t *testing.T) strand.Block {
	t.Helper()
	b, ok := strand.BlockOf(byName(t, "tooling"), "dependabot")
	if !ok || !b.Computed() {
		t.Fatal("tooling/dependabot is no computed block")
	}
	return b
}

// repository has files, by path, and components in the folders comps.
func repository(files map[string]string, received []string, comps ...string) strand.Repository {
	var paths []string
	for f := range files {
		paths = append(paths, f)
	}
	return strand.Repository{
		Files: paths, Components: comps,
		Read:     func(f string) string { return files[f] },
		Received: func(key string) bool { return slices.Contains(received, key) },
		Started:  func(key string) bool { return key == "github/settings" && !slices.Contains(received, key) },
	}
}

func ecosystems(text string) []string {
	var out []string
	dir := ""
	for _, line := range strings.Split(text, "\n") {
		if e, ok := strings.CutPrefix(line, "- package-ecosystem: "); ok {
			dir = e
		} else if d, ok := strings.CutPrefix(line, "  directory: "); ok {
			out = append(out, dir+" "+d)
		}
	}
	return out
}

func TestDependabot_entries(t *testing.T) {
	b := dependabot(t)
	if got := b.Text(repository(map[string]string{"tools/uv.lock": "x"}, nil, "tools")); got != weeklyUV {
		t.Errorf("text = %s", got)
	}
	got := ecosystems(b.Text(repository(map[string]string{
		"go.mod": "x", "ui/package.json": "x", "mac/Package.swift": "x", "rs/Cargo.toml": "x", "py/pyproject.toml": "x",
		"testdata/go.mod": "x", ".github/workflows/ci.yml": "x", "infra/main.tf": "x",
		preCommitYml: "repos:\n- repo: https://example.com/hooks\n",
	}, nil, ".", "ui", "mac", "rs", "py")))
	want := []string{"cargo /rs", "github-actions /", "gomod /", "npm /ui", "pre-commit /", "swift /mac", "terraform /infra"}
	if !slices.Equal(got, want) {
		t.Errorf("entries = %q, want %q", got, want)
	}
}

// @openspec strand-tooling#received-workflow
// @openspec strand-tooling#only-shared-workflows
// @openspec strand-tooling#only-shared-hooks
func TestDependabot_shared(t *testing.T) {
	b := dependabot(t)
	files := map[string]string{
		".github/workflows/pr-title.yml": "x", ".github/workflows/audit-python.yml": "x", ".github/workflows/ci-own.yml": "x",
		".github/workflows/terraform.yml": "x", "infra/main.tf": "x", "infra/modules/repository/main.tf": "x",
		preCommitYml: sharedHooks + "  - repo: 'https://example.com/hooks'\n  - repo: local\n",
	}
	shared := []string{"github/audit-python", "github/pr-title", "tooling/pre-commit"}
	text := b.Text(repository(files, shared))
	if !strings.Contains(text, excludeActions) || strings.Contains(text, "terraform.yml") || !strings.Contains(text, "terraform\n") {
		t.Errorf("text = %s", text)
	}
	if want := "  ignore:\n    - dependency-name: https://github.com/pre-commit/pre-commit-hooks\n"; !strings.Contains(text, want) || strings.Contains(text, "example.com") {
		t.Errorf("text = %s, want %s", text, want)
	}
	if text := b.Text(repository(files, nil)); strings.Contains(text, "exclude-paths") || strings.Contains(text, "ignore") {
		t.Errorf("where they started: %s", text)
	}

	// Dependabot fails on an entry that finds no file.
	delete(files, ".github/workflows/ci-own.yml")
	files[preCommitYml] = sharedHooks + "  - repo: local\n"
	if got := b.Text(repository(files, append(shared, "github/settings"))); got != "" {
		t.Errorf("only shared files: %s", got)
	}
}

func TestDependabot_ownEntries(t *testing.T) {
	b := dependabot(t)
	files := map[string]string{"extension/package.json": "x", "server/uv.lock": "x", "ui/package.json": "x", ".github/workflows/ci.yml": "x"}
	const block = "  # frip:begin tooling/dependabot\n  - package-ecosystem: uv\n    directory: /server\n  # frip:end tooling/dependabot\n"
	for name, c := range map[string]struct {
		own           string
		want, instead []string
	}{
		"one folder": {
			"updates:\n" + block + "  # - package-ecosystem: uv\n  - directory: \"/extension/\" # mine\n    package-ecosystem: 'npm'\n    groups:\n      a:\n        patterns:\n          - \"*\"\n",
			[]string{"github-actions /", "npm /ui", "uv /server"},
			[]string{"npm in /extension"},
		},
		"several folders": {
			"updates:\r\n- package-ecosystem: npm\r\n  directories:\r\n  - /extension\r\n- package-ecosystem: github-actions\r\n  directory: /\r\n",
			[]string{"uv /server"},
			[]string{"github-actions in /", "npm in /extension", "npm in /ui"},
		},
	} {
		files[dependabotYml] = c.own
		r := repository(files, nil, "extension", "server", "ui")
		if got := ecosystems(b.Text(r)); !slices.Equal(got, c.want) {
			t.Errorf("%s: entries = %q, want %q", name, got, c.want)
		}
		if got := strand.OwnUpdates(r); !slices.Equal(got, c.instead) {
			t.Errorf("%s: own = %q, want %q", name, got, c.instead)
		}
	}
	files[".github/dependabot.yaml"] = "updates:\n"
	if got := b.Text(repository(files, nil, "server")); got != "" {
		t.Errorf("beside a file with the other ending: %s", got)
	}
}

// An empty list below "updates:" is an error to Dependabot.
func TestDependabot_nothingLeft(t *testing.T) {
	b := dependabot(t)
	const file = "version: 2\nupdates:\n  # frip:begin tooling/dependabot\n  - package-ecosystem: uv\n    directory: /\n  # frip:end tooling/dependabot\n"
	files := map[string]string{dependabotYml: file}
	if got := b.Text(repository(files, nil, ".")); got != "[]\n" {
		t.Errorf("text = %q", got)
	}
	files[dependabotYml] = file + "  - package-ecosystem: docker\n    directory: /\n"
	if got := b.Text(repository(files, nil, ".")); got != "" {
		t.Errorf("with an own entry: %q", got)
	}
}

func TestDependabot_put(t *testing.T) {
	b := dependabot(t)
	for content, want := range map[string]string{
		"":                                    "version: 2\nupdates:\n  # frip:begin tooling/dependabot\n  - a\n  # frip:end tooling/dependabot\n",
		"version: 2\nupdates:\n# mine\n- b\n": "version: 2\nupdates:\n# frip:begin tooling/dependabot\n- a\n# frip:end tooling/dependabot\n# mine\n- b\n",
	} {
		if got, ok := b.Put(content, "- a\n"); !ok || got != want {
			t.Errorf("Put(%q) = %q, %v", content, got, ok)
		}
	}
}
