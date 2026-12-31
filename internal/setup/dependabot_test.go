package setup_test

import (
	"strings"
	"testing"
)

const (
	dependabotFile = ".github/dependabot.yml"
	begin          = "  # frip:begin tooling/dependabot\n"
	end            = "  # frip:end tooling/dependabot\n"
)

// @openspec strand-tooling#components-in-folders
func TestMake_dependabot(t *testing.T) {
	e := newEnv(t)
	e.blockUnits(t)
	dir := e.repo(t, "yarkie", map[string]string{yml: noCode, "tools/pyproject.toml": "[project]\nname = \"x\"\n", "tools/uv.lock": "x\n", ".pre-commit-config.yaml": "repos:\n  - repo: https://example.com/own\n"})
	opts := e.options(t, "tooling", dir)
	opts.Component = "."
	p := plan(t, opts)
	wants(t, describe(p), "tooling/pre-commit version 1 and tooling/dependabot on the new branch", dependabotFile)
	apply(t, p)
	got := git(t, dir, "show", "frip/setup-tooling:"+dependabotFile)
	wants(t, got, "version: 2\nupdates:\n"+begin, "uv\n    directory: /tools\n", "pre-commit\n    directory: /\n", "- dependency-name: https://example.com/hooks\n", end)
	if got := git(t, dir, "show", "frip/setup-tooling:"+yml); strings.Contains(got, "dependabot") {
		t.Errorf("recorded: %s", got)
	}
	git(t, dir, "merge", "-q", "--ff-only", "frip/setup-tooling")
	if p := plan(t, opts); len(p.Steps)+len(p.Leave)+len(p.Notes) != 0 {
		t.Errorf("again: %s", describe(p))
	}
}

// Alone, it needs nothing from the store.
func TestMake_dependabotOnly(t *testing.T) {
	e := newEnv(t)
	for name, tt := range map[string]struct {
		files map[string]string
		want  string
	}{
		"adds":        {goRepo(nil), "add tooling/dependabot on the new branch"},
		"no place":    {goRepo(map[string]string{dependabotFile: "version: 2\nupdates: []\n"}), "There is no place for the block"},
		"broken":      {goRepo(map[string]string{dependabotFile: "updates:\n" + begin}), "has no # frip:end tooling/dependabot: left alone"},
		"own entries": {goRepo(map[string]string{dependabotFile: "updates:\n- package-ecosystem: gomod\n  directory: /\n"}), ""},
	} {
		opts := e.options(t, "tooling", e.repo(t, strings.ReplaceAll(name, " ", "-"), tt.files))
		opts.Unit = "dependabot"
		got := describe(plan(t, opts))
		if tt.want == "" && strings.Contains(got, "add") || !strings.Contains(got, tt.want) {
			t.Errorf("%s: %q, want %q", name, got, tt.want)
		}
	}
}

// @openspec strand-tooling#own-entry-kept
func TestPull_dependabotOwnEntry(t *testing.T) {
	o := newOnline(t)
	const own = "  - package-ecosystem: npm\n    directory: /extension\n    commit-message:\n      prefix: chore(ext)\n"
	files := map[string]string{yml: noCode, dependabotFile: "version: 2\nupdates:\n" + own, "extension/package.json": "{}\n", "extension/a.ts": "x\n", "server/uv.lock": "x\n", "server/pyproject.toml": "[project]\nname = \"x\"\n"}
	p := plan(t, o.options(t, "tooling", o.repo(t, "nutrisho", files)))
	open(t, p)
	got := o.show(t, "nutrisho", dependabotFile)
	if !strings.HasPrefix(got, "version: 2\nupdates:\n"+begin+"  - package-ecosystem: uv\n    directory: /server\n") || !strings.HasSuffix(got, end+own) || strings.Count(got, "npm") != 1 {
		t.Errorf("file = %s", got)
	}
	wants(t, o.gh.pulls["me/nutrisho"].Body, "- adds tooling/dependabot\n", "has entries of its own that frip would write", "npm in /extension")
	if w, ok := p.DoWithout(); !ok {
		t.Error("no plan to do without it")
	} else {
		open(t, w)
		wants(t, o.show(t, "nutrisho", yml), "tooling/dependabot")
	}
}
