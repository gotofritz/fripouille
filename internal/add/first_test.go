package add_test

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/gotofritz/fripouille/internal/add"
)

// first is what a repository that is not there yet gets.
func (e *env) first(t *testing.T, files map[string]string) (add.Plan, error) {
	t.Helper()
	base := map[string][]byte{}
	for p, c := range files {
		base[p] = []byte(c)
	}
	return add.First(context.Background(), add.Options{Git: e.store.Git(), Store: e.store, Hub: e.hub, Before: base}, e.cfg, "api")
}

// keys are the units that p adds.
func keys(p add.Plan) []string {
	out := make([]string, 0, len(p.Units))
	for _, u := range p.Units {
		out = append(out, u.Key)
	}
	return out
}

func TestFirst(t *testing.T) {
	e := newEnv(t)
	e.everyUnits(t)
	got, err := e.first(t, map[string]string{"go.mod": "module api\n", ".fripouille.yml": "# kept\ncomponents:\n  .: { tags: [cli] }\n"})
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{"go.mod", "mk/go.mk", ".golangci.yml", ".agents/rules/cli.md", ".github/workflows/pr-title.yml", "AGENTS.md", "Makefile", "README.md"} {
		if got.Files[p] == nil {
			t.Errorf("no %s", p)
		}
	}
	wants(t, string(got.Files[".fripouille.yml"]), "# kept", "tags: [cli]", "make/go", "agents/cli")
	wants(t, string(got.Files["README.md"]), "# api")
	wants(t, strings.Join(keys(got), "\n")+"\n", "make/go\n", "agents/cli\n", "tooling/dependabot\n")
	if got.Files["infra/modules/repository/main.tf"] != nil || slices.Contains(keys(got), "github/settings") {
		t.Error("the settings are there")
	}
}

func TestFirst_leftOut(t *testing.T) {
	e := newEnv(t)
	e.everyUnits(t)
	got, err := e.first(t, map[string]string{"go.mod": "module api\n", ".fripouille.yml": "components: { .: {} }\nnot_needed: { .: [docs/contributing, tooling/dependabot] }\n"})
	if err != nil {
		t.Fatal(err)
	}
	if got.Files["CONTRIBUTING.md"] != nil || got.Files[".github/dependabot.yml"] != nil || slices.Contains(keys(got), "docs/contributing") {
		t.Errorf("units = %v", got.Units)
	}
}

func TestFirst_notStored(t *testing.T) {
	e := newEnv(t)
	e.version(t, "agents/rust", 1, map[string]string{".agents/rules/rust.md": "# Rust\n"})
	got, err := e.first(t, map[string]string{"Cargo.toml": "[package]\n", ".fripouille.yml": "components: { .: {} }\n"})
	if err != nil {
		t.Fatal(err)
	}
	wants(t, strings.Join(got.NotStored, "\n"), "make/rust")
}

func TestFirst_unitThatAnotherCallsFor(t *testing.T) {
	e := newEnv(t)
	e.version(t, "github/release-go", 1, map[string]string{".github/workflows/auto-release.yml": "name: Release\non: push\njobs:\n  mac:\n    runs-on: macos-latest\n    steps: []\n"})
	e.version(t, "github/retry", 1, map[string]string{".github/workflows/retry.yml": "name: Retry\non: workflow_run\njobs: {}\n"})
	yml := "components: { .: { tags: [cli] } }\n"
	got, err := e.first(t, map[string]string{"go.mod": "module api\n", ".fripouille.yml": yml})
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(keys(got), "github/retry") || got.Files[".github/workflows/retry.yml"] == nil {
		t.Errorf("a macOS job without the retry: %v", got.Units)
	}
	got, err = e.first(t, map[string]string{"go.mod": "module api\n", ".fripouille.yml": yml + "not_needed: { .: [github/retry] }\n"})
	if err != nil || slices.Contains(keys(got), "github/retry") {
		t.Errorf("declared as not needed: %v, %v", got.Units, err)
	}
}
