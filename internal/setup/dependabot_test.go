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

const (
	macJob    = "on: push\njobs:\n  t: { runs-on: xcode-27 }\n"
	retryFile = ".github/workflows/retry.yml"
	excluded  = "    exclude-paths:\n      - " + retryFile + "\n"
)

// withBlock gives the repository in dir the block for what is in it now.
func (e *env) withBlock(t *testing.T, dir string) {
	t.Helper()
	opts := e.options(t, "tooling", dir)
	opts.Unit = "dependabot"
	apply(t, plan(t, opts))
	git(t, dir, "merge", "-q", "--ff-only", "frip/setup-tooling")
	git(t, dir, "branch", "-D", "frip/setup-tooling")
}

// @openspec setup#another-shared-workflow
// @openspec setup#shared-workflow-and-dependabot-s-block
func TestPull_dependabotWorkedOutAgain(t *testing.T) {
	o := newOnline(t)
	o.version(t, "github/retry", 1, map[string]string{retryFile: "shared\n"})
	dir := o.repo(t, "podcast-creator", goRepo(map[string]string{".github/workflows/ci.yml": macJob}))
	o.withBlock(t, dir)
	git(t, dir, "push", "-q", "origin", "HEAD:main")
	before := git(t, dir, "show", "HEAD:"+dependabotFile)

	opts := o.options(t, "github", o.root)
	opts.Unit = "retry"
	p := all(t, opts)["me/podcast-creator"]
	if want := "adds github/retry, and works out tooling/dependabot again"; p.Brief != want {
		t.Errorf("brief = %q, want %q", p.Brief, want)
	}
	wants(t, describe(p), "working out tooling/dependabot again", "it merges by itself")
	if pull := open(t, p); pull.LeaveOpen != "" {
		t.Errorf("left open: %s", pull.LeaveOpen)
	}
	pr := o.gh.pulls["me/podcast-creator"]
	if pr.Title != "chore: frip setup github: add github/retry version 1" {
		t.Errorf("title = %q", pr.Title)
	}
	wants(t, pr.Body, "- adds github/retry version 1\n- works out the block of tooling/dependabot again\n")
	if got := o.show(t, "podcast-creator", dependabotFile); strings.Replace(got, excluded, "", 1) != before || got == before {
		t.Errorf("file = %s, want the exclude-paths and no other change in %s", got, before)
	}
	git(t, dir, "fetch", "-q", "origin", pr.Head)
	git(t, dir, "merge", "-q", "--ff-only", "FETCH_HEAD")
	o.wantCurrent(t, "podcast-creator", "tooling", "dependabot")

	w, _ := p.DoWithout()
	open(t, w)
	if got := o.show(t, "podcast-creator", dependabotFile); got != before {
		t.Errorf("without the unit: %s", got)
	}
}

func TestMake_dependabotWorkedOutAgain(t *testing.T) {
	w := newWorld(t)
	w.version(t, "github/retry", 1, map[string]string{retryFile: "shared\n"})
	dir := w.repo(t, "timbuktu", goRepo(map[string]string{".github/workflows/ci.yml": macJob}))
	w.withBlock(t, dir)
	opts := w.options(t, dir)
	offline(t, w, &opts)
	opts.Unit = "retry"
	p := plan(t, opts)
	wants(t, describe(p), "add github/retry version 1 on the new branch frip/setup-github", "working out tooling/dependabot again")
	apply(t, p)
	wants(t, git(t, dir, "show", "frip/setup-github:"+dependabotFile), excluded)
}

// @openspec setup#block-that-stays-the-same
// @openspec setup#no-block-to-write-again
// @openspec setup#nothing-else-to-add
func TestMake_dependabotLeftAlone(t *testing.T) {
	const old = "updates:\n" + begin + "  - package-ecosystem: npm\n    directory: /\n" + end
	for name, tt := range map[string]struct {
		files map[string]string
		block bool
		want  string
	}{
		"same block":        {goRepo(nil), true, "add make/common"},
		"no file":           {goRepo(nil), false, "add make/common"},
		"no block":          {goRepo(map[string]string{dependabotFile: "updates: []\n"}), false, "add make/common"},
		"broken block":      {goRepo(map[string]string{dependabotFile: "updates:\n" + begin}), false, "add make/common"},
		"nothing to add":    {map[string]string{yml: noCode, dependabotFile: old, "a.md": "a\n"}, false, ""},
		"behind and adding": {goRepo(map[string]string{dependabotFile: old}), false, "working out tooling/dependabot again"},
	} {
		t.Run(name, func(t *testing.T) {
			e := newEnv(t)
			e.makeUnits(t)
			dir := e.repo(t, "a", tt.files)
			if tt.block {
				e.withBlock(t, dir)
			}
			p := plan(t, e.options(t, "make", dir))
			if tt.want == "" {
				if got := describe(p); got != "" {
					t.Errorf("plan = %s", got)
				}
				return
			}
			wants(t, describe(p), tt.want)
			apply(t, p)
			changed := strings.Contains(git(t, dir, "diff", "--name-only", "HEAD", "frip/setup-make"), dependabotFile)
			if want := name == "behind and adding"; changed != want {
				t.Errorf("%s changed: %v, want %v", dependabotFile, changed, want)
			}
		})
	}
}
