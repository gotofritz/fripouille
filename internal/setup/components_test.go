package setup_test

import (
	"context"
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/gotofritz/fripouille/internal/gitx"
	"github.com/gotofritz/fripouille/internal/setup"
	"github.com/gotofritz/fripouille/internal/status"
)

const pyProject = "[project]\nname = \"x\"\n"

// serverAndExtension is a repository with nothing in its top folder.
func serverAndExtension() map[string]string {
	return map[string]string{
		yml:                     "components:\n  server: { function: web }\n  extension: { function: browser-extension }\n",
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
	opts := status.Options{Root: e.root, Config: e.cfg, Git: gitx.NewRunner(), GitHub: &fakeGitHub{}, Units: e.hub.Units}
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
	wants(t, describe(p), "add tooling/gitignore version 1, tooling/pre-commit version 1 and tooling/dependabot, tooling/eslint version 1 in extension, and tooling/ruff version 1 in server on the new branch frip/setup-tooling")
	if len(p.Steps) != 1 {
		t.Fatalf("%d steps, want 1", len(p.Steps))
	}
	apply(t, p)
	const branch = "frip/setup-tooling"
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
	if p := plan(t, e.options(t, "tooling", dir)); len(p.Steps) != 0 {
		t.Errorf("again: %s", describe(p))
	}
}

func TestMake_outerFolderFirst(t *testing.T) {
	e := newEnv(t)
	e.toolingUnits(t)
	inner := pyRepo(map[string]string{"tools/pyproject.toml": pyProject, "tools/x.py": "x = 1\n"})
	inner[yml] = "components:\n  .: { function: cli }\n  tools: { function: cli }\n"
	dir := e.repo(t, "a", inner)
	opts := e.options(t, "tooling", dir)
	opts.Unit = "ruff"
	p := plan(t, opts)
	wants(t, describe(p), "add tooling/ruff version 1 on the new branch")
	apply(t, p)
	if got := files(t, dir, "frip/setup-tooling"); slices.Contains(got, "tools/ruff.shared.toml") {
		t.Errorf("tools has its own: %v", got)
	}
	git(t, dir, "merge", "-q", "--ff-only", "frip/setup-tooling")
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
	wants(t, describe(p), "add make/common version 1 and make/python version 1 in tools, and make/common version 1 and make/typescript version 1 in ui on the new branch frip/setup-make",
		"with a first tools/Makefile and ui/Makefile")
	apply(t, p)
	const branch = "frip/setup-make"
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

func TestMake_includeFromAbove(t *testing.T) {
	for name, tt := range map[string]struct {
		extra map[string]string
		want  func(t *testing.T, dir string, p setup.Plan)
	}{
		"held already": {map[string]string{"Makefile": "include mk/common.mk\n", "mk/common.mk": commonMK}, nil},
		"added now":    {map[string]string{"Makefile": "x:\n"}, nil},
		"own Makefile": {map[string]string{"Makefile": "x:\n", "tools/Makefile": "y:\n"}, func(t *testing.T, _ string, p setup.Plan) {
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
			if got := git(t, dir, "show", "frip/setup-make:tools/Makefile"); got != "include ../mk/common.mk\ninclude mk/python.mk\n" {
				t.Errorf("tools/Makefile = %s", got)
			}
			if got := git(t, dir, "ls-tree", "-r", "--name-only", "frip/setup-make"); strings.Contains(got, "tools/mk/common.mk") {
				t.Errorf("a second copy: %s", got)
			}
		})
	}
}

// No shared include is about the code in infra, so frip starts nothing there.
func TestMake_makeWithoutCode(t *testing.T) {
	e := newEnv(t)
	e.makeUnits(t)
	dir := e.repo(t, "blog", map[string]string{yml: noCode, "a.md": "a\n", "infra/main.tf": "terraform {}\n"})
	opts := e.options(t, "make", dir)
	if got := describe(plan(t, opts)); got != "" {
		t.Errorf("plan = %s", got)
	}
	opts.Component = "."
	wants(t, describe(plan(t, opts)), "add make/common version 1 on the new branch frip/setup-make", "with a first Makefile")
}

func TestMake_notNeededInOneComponent(t *testing.T) {
	e := newEnv(t)
	e.toolingUnits(t)
	dir := e.repo(t, "a", map[string]string{
		yml:                     "components:\n  server: { function: web }\n  tools: { function: cli }\nnot_needed:\n  tools: [tooling/ruff]\n",
		"server/pyproject.toml": pyProject, "server/x.py": "x = 1\n",
		"tools/pyproject.toml": pyProject, "tools/x.py": "x = 1\n",
	})
	opts := e.options(t, "tooling", dir)
	opts.Unit = "ruff"
	got := describe(plan(t, opts))
	wants(t, got, "add tooling/ruff version 1 in server on", "tooling/ruff is declared as not needed in tools: left out")
	opts.Component = "tools"
	if _, err := setup.Make(context.Background(), opts); err == nil || !strings.Contains(err.Error(), "not_needed") {
		t.Errorf("only where it is not needed: %v", err)
	}
}

func TestMakeAll_everyComponent(t *testing.T) {
	o := newOnline(t)
	o.ruffAndESLint(t)
	o.makeUnits(t)
	o.repo(t, "nutrisho", serverAndExtension())
	o.repo(t, "docs", map[string]string{yml: noCode})

	for strandName, want := range map[string]struct{ brief, without, server, extension string }{
		"tooling": {
			"adds tooling/dependabot, tooling/eslint in extension, and tooling/ruff in server",
			"records tooling/dependabot, tooling/eslint in extension, and tooling/ruff in server as not needed",
			"server: [tooling/ruff]", "extension: [tooling/eslint]",
		},
		"make": {
			"adds make/common and make/typescript in extension, and make/common and make/python in server",
			"records make/common and make/typescript in extension, and make/common and make/python in server as not needed",
			"server: [make/common, make/python]", "extension: [make/common, make/typescript]",
		},
	} {
		t.Run(strandName, func(t *testing.T) {
			plans := all(t, o.options(t, strandName, o.root))
			if p := plans["me/docs"]; len(p.Steps)+len(p.Leave)+len(p.Notes) != 0 || p.Err != nil || p.Skipped != "" {
				t.Errorf("docs: %+v", p)
			}
			p := plans["me/nutrisho"]
			if p.Brief != want.brief {
				t.Errorf("brief = %q, want %q", p.Brief, want.brief)
			}
			open(t, p)
			pr := o.gh.pulls["me/nutrisho"]
			wants(t, pr.Body, "in extension\n", "in server\n")
			if !strings.HasPrefix(pr.Head, "frip/setup-"+strandName+"-2026-12-25-1") {
				t.Errorf("branch = %s", pr.Head)
			}

			w, ok := p.DoWithout()
			if !ok || w.Brief != want.without {
				t.Fatalf("DoWithout = %q, %v, want %q", w.Brief, ok, want.without)
			}
			open(t, w)
			wants(t, o.show(t, "nutrisho", yml), want.server, want.extension)
		})
	}
}
