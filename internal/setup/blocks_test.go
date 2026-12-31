package setup_test

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gotofritz/fripouille/internal/setup"
)

const (
	ignoreBlock = "# frip:begin tooling/gitignore\n.env\n.venv/\n# frip:end tooling/gitignore\n"
	hooksText   = "- repo: https://example.com/hooks\n  hooks:\n    - id: check-yaml\n    - id: check-toml\n"
	hooksBlock  = "  # frip:begin tooling/pre-commit\n  - repo: https://example.com/hooks\n    hooks:\n      - id: check-yaml\n      - id: check-toml\n  # frip:end tooling/pre-commit\n"
	noCode      = "components: {}\n"
	yml         = ".fripouille.yml"
)

func (e *env) blockUnits(t *testing.T) {
	t.Helper()
	e.version(t, "tooling/gitignore", 1, map[string]string{".gitignore": ".env\n.venv/\n"})
	e.version(t, "tooling/pre-commit", 1, map[string]string{".pre-commit-config.yaml": hooksText})
}

func TestMake_blocks(t *testing.T) {
	const own = "output/\n.env"
	e := newEnv(t)
	e.toolingUnits(t)
	e.blockUnits(t)
	files := twoComponents()
	files[".gitignore"] = own
	files["tools/pyproject.toml"] = "[project]\nname = \"x\"\n"
	dir := e.repo(t, "podcast-creator", files)
	put(t, dir, ".gitignore", own+"\nnot committed\n")

	p := plan(t, e.options(t, "tooling", dir))
	wants(t, describe(p), "add tooling/gitignore version 1, tooling/pre-commit version 1 and tooling/dependabot on the new branch frip/setup-tooling",
		"with a first .pre-commit-config.yaml and .github/dependabot.yml", "putting a block in .gitignore", ".gitignore has these outside the block too", ".env")
	if got := describe(p); strings.Contains(got, "replacing") || strings.Contains(got, "ruff") {
		t.Errorf("plan = %s", got)
	}
	apply(t, p)
	const branch = "frip/setup-tooling:"
	if got := git(t, dir, "show", branch+".gitignore"); got != ignoreBlock+"\n"+own {
		t.Errorf(".gitignore = %q", got)
	}
	if got := git(t, dir, "show", branch+".pre-commit-config.yaml"); got != "repos:\n"+hooksBlock {
		t.Errorf(".pre-commit-config.yaml = %q", got)
	}
	wants(t, git(t, dir, "show", branch+yml), "tooling/gitignore: {version: 1, path: .gitignore}", "tooling/pre-commit: {version: 1, path: .pre-commit-config.yaml}")

	git(t, dir, "checkout", "-q", "--", ".gitignore")
	git(t, dir, "merge", "-q", "--ff-only", "frip/setup-tooling")
	if p := plan(t, e.options(t, "tooling", dir)); len(p.Steps)+len(p.Leave)+len(p.Notes) != 0 {
		t.Errorf("again: %s", describe(p))
	}
	if got := describe(plan(t, e.options(t, "tooling", filepath.Join(dir, "tools")))); !strings.Contains(got, "add tooling/ruff version 1 to tools") {
		t.Errorf("in a component: %s", got)
	}
}

func TestPull_hookInBoth(t *testing.T) {
	o := newOnline(t)
	o.blockUnits(t)
	own := "fail_fast: true\nrepos:\n  - repo: local\n    hooks:\n      - id: check-yaml\n      - id: ruff\n"
	opts := o.options(t, "tooling", o.repo(t, "miyagi", map[string]string{yml: noCode, ".pre-commit-config.yaml": own}))
	opts.Unit = "pre-commit"
	if pull := open(t, plan(t, opts)); !strings.Contains(pull.LeaveOpen, "a block in .pre-commit-config.yaml") {
		t.Errorf("left open: %q", pull.LeaveOpen)
	}
	if got := o.show(t, "miyagi", ".pre-commit-config.yaml"); got != strings.Replace(own, "repos:\n", "repos:\n"+hooksBlock, 1) {
		t.Errorf(".pre-commit-config.yaml = %q", got)
	}
	body := o.gh.pulls["me/miyagi"].Body
	wants(t, body, "puts a block in .pre-commit-config.yaml", "Take them out", "check-yaml")
	if strings.Contains(body, "ruff") || strings.Contains(body, "check-toml") {
		t.Errorf("the description names a hook that is in one place only:\n%s", body)
	}
}

func TestMake_noPlaceForBlock(t *testing.T) {
	e := newEnv(t)
	e.blockUnits(t)
	dir := e.repo(t, "a", map[string]string{yml: noCode, ".pre-commit-config.yaml": "repos: []\n"})
	opts := e.options(t, "tooling", dir)
	opts.Unit = "pre-commit"
	p := plan(t, opts)
	if len(p.Steps) != 0 {
		t.Errorf("steps = %s", describe(p))
	}
	wants(t, describe(p), "no place for the block in .pre-commit-config.yaml", hooksBlock)
}

func TestMake_blockThere(t *testing.T) {
	for name, tt := range map[string]struct{ content, want string }{
		"broken":       {"a\n# frip:begin tooling/gitignore\n", "left alone"},
		"not recorded": {"a\n" + strings.Replace(ignoreBlock, ".venv/", "x", 1), "putting a block in .gitignore"},
	} {
		t.Run(name, func(t *testing.T) {
			e := newEnv(t)
			e.blockUnits(t)
			dir := e.repo(t, "a", map[string]string{yml: noCode, ".gitignore": tt.content})
			opts := e.options(t, "tooling", dir)
			opts.Unit = "gitignore"
			p := plan(t, opts)
			wants(t, describe(p), tt.want)
			if name == "broken" {
				if len(p.Steps) != 0 {
					t.Errorf("steps = %s", describe(p))
				}
				return
			}
			apply(t, p)
			if got := git(t, dir, "show", "frip/setup-tooling:.gitignore"); got != "a\n"+ignoreBlock {
				t.Errorf(".gitignore = %q", got)
			}
		})
	}
}

func TestMake_repositoryUnitFromComponent(t *testing.T) {
	e := newEnv(t)
	e.blockUnits(t)
	dir := e.repo(t, "a", twoComponents())
	opts := e.options(t, "tooling", filepath.Join(dir, "tools"))
	opts.Unit = "gitignore"
	wants(t, describe(plan(t, opts)), "add tooling/gitignore version 1 on the new branch frip/setup-tooling")
	opts.Component = "tools"
	if _, err := setup.Make(context.Background(), opts); err == nil || !strings.Contains(err.Error(), "whole repository") {
		t.Errorf("with a component: %v", err)
	}
}

func TestMakeAll_tooling(t *testing.T) {
	o := newOnline(t)
	o.toolingUnits(t)
	o.blockUnits(t)
	o.repo(t, "docs", map[string]string{yml: noCode})
	o.repo(t, "py", pyRepo(nil))
	files := twoComponents()
	files[yml] += "not_needed:\n  .: [tooling/pre-commit]\n"
	o.repo(t, "nested", files)
	plans := all(t, o.options(t, "tooling", o.root))
	wants(t, describe(plans["me/docs"]), "add tooling/gitignore version 1 and tooling/pre-commit version 1 in a pull request")
	wants(t, describe(plans["me/py"]), "tooling/gitignore version 1, tooling/pre-commit version 1 and tooling/ruff version 1")
	if got := describe(plans["me/nested"]); !strings.Contains(got, "add tooling/gitignore version 1 and tooling/dependabot in a pull request") {
		t.Errorf("nested: %s", got)
	}
}
