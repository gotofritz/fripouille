package add_test

import (
	"context"
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/gotofritz/fripouille/internal/gitx"
	"github.com/gotofritz/fripouille/internal/status"
	"github.com/gotofritz/fripouille/internal/update"
)

const pyProject = "[project]\nname = \"x\"\n"

// serverAndExtension is a repository with nothing in its top folder.
func serverAndExtension() map[string]string {
	return map[string]string{
		yml:                     "components:\n  server: {}\n  extension: { tags: [browser-extension] }\n",
		"server/pyproject.toml": pyProject, "server/x.py": "x = 1\n",
		"extension/package.json": "{}\n", "extension/tsconfig.json": "{}\n", "extension/a.ts": "let a = 1\n",
	}
}

func (e *env) ruffAndESLint(t *testing.T) {
	t.Helper()
	e.version(t, "tooling/ruff", 1, map[string]string{"ruff.shared.toml": sharedRuff})
	e.version(t, "tooling/eslint", 1, map[string]string{"eslint.shared.js": "export default [];\n"})
}

// wantNothingMissing checks that status lists no missing unit that the store has.
func (e *env) wantNothingMissing(t *testing.T, name string, strands ...string) {
	t.Helper()
	opts := status.Options{Root: e.root, Config: e.cfg, Git: gitx.NewRunner(), GitHub: &github{}, Units: e.hub.Units}
	for _, s := range strands {
		opts.Strands = append(opts.Strands, strandNamed(t, s))
	}
	res, err := status.Run(context.Background(), opts)
	if err != nil {
		t.Fatal(err)
	}
	for _, sn := range strands {
		if got := res.Report.ByInstance[name].Strands[sn].MissingUnits; len(got) > 0 {
			t.Errorf("status: %s lacks %v", sn, got)
		}
	}
}

func TestMake_everyComponent(t *testing.T) {
	e := newEnv(t)
	e.ruffAndESLint(t)
	e.blockUnits(t)
	dir := e.repo(t, "nutrisho", serverAndExtension())

	p := plan(t, e.options(t, "tooling", filepath.Join(dir, "server")))
	wants(t, describe(p), "add tooling/gitignore version 1, tooling/pre-commit version 1 and tooling/dependabot, tooling/eslint version 1 in extension, and tooling/ruff version 1 in server on the new branch")
	apply(t, p)
	got := files(t, dir, branch)
	for _, f := range []string{"extension/eslint.shared.js", "server/ruff.shared.toml", "server/.ruff.toml", ".gitignore", ".github/dependabot.yml"} {
		if !slices.Contains(got, f) {
			t.Errorf("the branch lacks %s: %v", f, got)
		}
	}
	wants(t, git(t, dir, "show", branch+":"+yml), "path: server/ruff.shared.toml", "path: extension/eslint.shared.js", "path: .gitignore")
	wants(t, git(t, dir, "show", branch+":.github/dependabot.yml"), "/extension")

	git(t, dir, "merge", "-q", "--ff-only", branch)
	e.wantNothingMissing(t, "nutrisho", "tooling")
	if p := plan(t, e.options(t, "tooling", dir)); len(p.Files) != 0 {
		t.Errorf("again: %s", describe(p))
	}
}

// @openspec update#component-in-a-component
func TestMake_outerFolderFirst(t *testing.T) {
	e := newEnv(t)
	e.toolingUnits(t)
	inner := pyRepo(map[string]string{"tools/pyproject.toml": pyProject, "tools/x.py": "x = 1\n"})
	inner[yml] = "components:\n  .: { tags: [cli] }\n  tools: { tags: [cli] }\n"
	dir := e.repo(t, "a", inner)
	opts := e.options(t, "tooling", dir)
	opts.Unit = "ruff"
	p := plan(t, opts)
	wants(t, describe(p), "add tooling/ruff version 1 on the new branch")
	apply(t, p)
	if got := files(t, dir, branch); slices.Contains(got, "tools/ruff.shared.toml") {
		t.Errorf("tools has its own: %v", got)
	}
	git(t, dir, "merge", "-q", "--ff-only", branch)
	e.wantNothingMissing(t, "a", "tooling")
	if got := describe(plan(t, opts)); got != "" {
		t.Errorf("again: %s", got)
	}

	opts.Component = "tools"
	if got := describe(plan(t, opts)); got != "" {
		t.Errorf("tools has it from above, but: %s", got)
	}
}

func TestMake_makeInEveryComponent(t *testing.T) {
	e := newEnv(t)
	e.makeUnits(t)
	dir := e.repo(t, "events", twoComponents())
	p := plan(t, e.options(t, "make", dir))
	wants(t, describe(p), "add make/common version 1 and make/python version 1 in tools, and make/common version 1 and make/typescript version 1 in ui on the new branch",
		"with a first tools/Makefile and ui/Makefile")
	apply(t, p)
	if got := git(t, dir, "show", branch+":tools/Makefile"); got != "include mk/common.mk\ninclude mk/python.mk\n" {
		t.Errorf("tools/Makefile = %s", got)
	}
	for _, f := range []string{"Makefile", "mk/common.mk"} {
		if slices.Contains(files(t, dir, branch), f) {
			t.Errorf("%s was added, where there is no code", f)
		}
	}
	git(t, dir, "merge", "-q", "--ff-only", branch)
	e.wantNothingMissing(t, "events", "make")
}

// @openspec update#include-from-above
func TestMake_includeFromAbove(t *testing.T) {
	for name, tt := range map[string]struct {
		extra map[string]string
		want  func(t *testing.T, dir string, p planned)
	}{
		"held already": {map[string]string{"Makefile": "include mk/common.mk\n", "mk/common.mk": commonMK}, nil},
		"added now":    {map[string]string{"Makefile": "x:\n"}, nil},
		"own Makefile": {map[string]string{"Makefile": "x:\n", "tools/Makefile": "y:\n"}, func(t *testing.T, _ string, p planned) {
			t.Helper()
			wants(t, describe(p), "tools/Makefile is yours, so frip leaves it alone. Add these lines to it, and take out the targets the includes now have:\ninclude ../mk/common.mk\ninclude mk/python.mk\n")
		}},
	} {
		t.Run(name, func(t *testing.T) {
			e := newEnv(t)
			e.makeUnits(t)
			files := twoComponents()
			maps.Copy(files, tt.extra)
			dir := e.repo(t, "a", files)
			p := plan(t, e.options(t, "make", dir))
			if tt.want != nil {
				tt.want(t, dir, p)
				return
			}
			apply(t, p)
			if got := git(t, dir, "show", branch+":tools/Makefile"); got != "include ../mk/common.mk\ninclude mk/python.mk\n" {
				t.Errorf("tools/Makefile = %s", got)
			}
			if got := git(t, dir, "ls-tree", "-r", "--name-only", branch); strings.Contains(got, "tools/mk/common.mk") {
				t.Errorf("a second copy: %s", got)
			}
		})
	}
}

// No shared include is about the code in infra, so frip starts nothing there.
// @openspec update#make-without-code
func TestMake_makeWithoutCode(t *testing.T) {
	e := newEnv(t)
	e.makeUnits(t)
	dir := e.repo(t, "blog", map[string]string{yml: noCode, "a.md": "a\n", "infra/main.tf": "terraform {}\n"})
	opts := e.options(t, "make", dir)
	if got := describe(plan(t, opts)); got != "" {
		t.Errorf("plan = %s", got)
	}
	opts.Component = "."
	wants(t, describe(plan(t, opts)), "add make/common version 1 on the new branch", "with a first Makefile")
}

// @openspec update#not-needed-in-one-component
func TestMake_notNeededInOneComponent(t *testing.T) {
	e := newEnv(t)
	e.toolingUnits(t)
	dir := e.repo(t, "a", map[string]string{
		yml:                     "components:\n  server: {}\n  tools: { tags: [cli] }\nnot_needed:\n  tools: [tooling/ruff]\n",
		"server/pyproject.toml": pyProject, "server/x.py": "x = 1\n",
		"tools/pyproject.toml": pyProject, "tools/x.py": "x = 1\n",
	})
	opts := e.options(t, "tooling", dir)
	opts.Unit = "ruff"
	got := describe(plan(t, opts))
	wants(t, got, "add tooling/ruff version 1 in server on")
	opts.Component = "tools"
	if _, err := update.Make(context.Background(), opts); err == nil || !strings.Contains(err.Error(), "not_needed") {
		t.Errorf("only where it is not needed: %v", err)
	}
}

func TestWithout_everyComponent(t *testing.T) {
	o := newOnline(t)
	o.ruffAndESLint(t)
	o.repo(t, "nutrisho", serverAndExtension())
	o.repo(t, "docs", map[string]string{yml: noCode})
	plans := all(t, o.options(t, "tooling", o.root))
	if got := describe(plans["me/docs"]); got != "" {
		t.Errorf("docs: %s", got)
	}
	p := plans["me/nutrisho"]
	open(t, p)
	wants(t, o.gh.pulls["me/nutrisho"].Body, "in extension\n", "in server\n")
	open(t, p.without(t))
	wants(t, o.show(t, "nutrisho", yml), "server: [tooling/ruff]", "extension: [tooling/eslint]")
}
