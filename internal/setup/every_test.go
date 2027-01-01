package setup_test

import (
	"context"
	"strings"
	"testing"

	"github.com/gotofritz/fripouille/internal/gitx"
	"github.com/gotofritz/fripouille/internal/setup"
	"github.com/gotofritz/fripouille/internal/status"
	"github.com/gotofritz/fripouille/internal/strand"
)

// everyUnits puts units of every strand in the store.
func (e *env) everyUnits(t *testing.T) {
	t.Helper()
	e.makeUnits(t)
	e.version(t, "agents/common", 1, map[string]string{".agents/rules/common.md": "# Common\n"})
	e.version(t, "agents/go", 1, map[string]string{".agents/rules/go.md": "# Go\n"})
	e.version(t, "agents/cli", 1, map[string]string{".agents/rules/cli.md": "# CLI\n"})
	e.version(t, "docs/contributing", 1, map[string]string{"CONTRIBUTING.md": "# Contributing\n"})
	e.version(t, "github/pr-title", 1, map[string]string{".github/workflows/pr-title.yml": "name: PR title\non: pull_request\njobs:\n  t:\n    steps:\n      - uses: a/b@v1\n"})
	e.version(t, "github/settings", 1, map[string]string{module: "resource {}\n"})
	e.version(t, "tooling/golangci-lint", 1, map[string]string{".golangci.yml": "version: 2\n"})
	e.version(t, "tooling/gitignore", 1, map[string]string{".gitignore": ".env\n"})
}

// all is options for every strand.
func (e *env) all(t *testing.T, cwd string) setup.Options {
	t.Helper()
	opts := e.options(t, "make", cwd)
	opts.Strand = nil
	return opts
}

func TestMake_everyStrand(t *testing.T) {
	e := newEnv(t)
	e.everyUnits(t)
	dir := e.repo(t, "api", goRepo(nil))
	before := checkout(t, dir)
	p := plan(t, e.all(t, dir))
	if len(p.Steps) != 1 || p.Asks {
		t.Fatalf("plan = %+v", p)
	}
	wants(t, describe(p), "on the new branch frip/setup", "github/settings", "run frip setup github")
	if strings.Contains(describe(p), "again") {
		t.Errorf("a new block is not worked out again: %s", describe(p))
	}
	apply(t, p)
	if after := checkout(t, dir); after != before {
		t.Errorf("the checkout changed: %s, was %s", after, before)
	}
	const branch = "frip/setup"
	if n := strings.TrimSpace(git(t, dir, "rev-list", "--count", "HEAD.."+branch)); n != "1" {
		t.Errorf("%s commits", n)
	}
	wants(t, strings.Join(files(t, dir, branch), "\n")+"\n", ".agents/rules/cli.md", ".github/workflows/pr-title.yml", ".github/dependabot.yml", ".golangci.yml", ".gitignore",
		"AGENTS.md", "CONTRIBUTING.md", "Makefile", "README.md", "mk/go.mk")
	wants(t, git(t, dir, "show", branch+":.fripouille.yml"), "# kept", "agents/common", "docs/contributing", "github/pr-title", "make/go", "tooling/golangci-lint")
	wants(t, git(t, dir, "show", branch+":.github/dependabot.yml"), "gomod")

	git(t, dir, "merge", "-q", "--ff-only", branch)
	res, err := status.Run(context.Background(), status.Options{Root: e.root, Config: e.cfg, Git: gitx.NewRunner(), GitHub: &fakeGitHub{}, Units: e.hub.Units, Strands: strand.All()})
	if err != nil {
		t.Fatal(err)
	}
	for name, s := range res.Report.ByInstance["api"].Strands {
		if s == nil {
			t.Errorf("%s: nothing there", name)
			continue
		}
		want := ""
		if name == "github" {
			want = "github/settings"
		}
		if got := strings.Join(s.MissingUnits["."], " "); !strings.Contains(want, got) || (got == "") != (want == "") {
			t.Errorf("%s: missing %q, want %q", name, got, want)
		}
	}
	if p = plan(t, e.all(t, dir)); len(p.Steps)+len(p.Leave) != 0 {
		t.Errorf("after the merge: %s", describe(p))
	}
}

func TestMake_everyStrandOnlyMakeLacks(t *testing.T) {
	e := newEnv(t)
	e.everyUnits(t)
	dir := e.repo(t, "api", goRepo(nil))
	apply(t, plan(t, e.all(t, dir)))
	git(t, dir, "merge", "-q", "--ff-only", "frip/setup")
	git(t, dir, "branch", "-d", "frip/setup")
	git(t, dir, "rm", "-q", "-r", "mk")
	yml := git(t, dir, "show", "HEAD:.fripouille.yml")
	var kept []string
	for _, l := range strings.SplitAfter(yml, "\n") {
		if !strings.Contains(l, "make/") {
			kept = append(kept, l)
		}
	}
	put(t, dir, ".fripouille.yml", strings.Join(kept, ""))
	git(t, dir, "add", ".")
	git(t, dir, "commit", "-q", "-m", "no make")
	apply(t, plan(t, e.all(t, dir)))
	if got := strings.Fields(git(t, dir, "diff", "--name-only", "HEAD", "frip/setup")); strings.Join(got, " ") != ".fripouille.yml mk/common.mk mk/go.mk mk/go/cover.sh" {
		t.Errorf("changed %v", got)
	}
}

func TestMake_everyStrandRefusals(t *testing.T) {
	e := newEnv(t)
	dir := e.repo(t, "api", goRepo(nil))
	if _, err := setup.Make(context.Background(), e.all(t, dir)); err == nil || !strings.Contains(err.Error(), "the store has no units") {
		t.Errorf("empty store: error = %v", err)
	}
	opts := e.all(t, dir)
	opts.Component = "ui"
	if _, err := setup.Make(context.Background(), opts); err == nil || !strings.Contains(err.Error(), "one strand") {
		t.Errorf("component: error = %v", err)
	}
	opts = e.all(t, dir)
	opts.Outside.Renew = true
	if _, err := setup.Make(context.Background(), opts); err == nil || !strings.Contains(err.Error(), "frip setup github") {
		t.Errorf("renew: error = %v", err)
	}
}

func TestPull_everyStrand(t *testing.T) {
	o := newOnline(t)
	o.everyUnits(t)
	o.repo(t, "a", goRepo(nil))
	o.repo(t, "b", goRepo(nil))
	opts := o.options(t, "make", o.root)
	opts.Strand = nil
	plans, err := setup.MakeAll(context.Background(), opts)
	if err != nil || len(plans) != 2 {
		t.Fatalf("plans = %+v, error = %v", plans, err)
	}
	for _, p := range plans {
		open(t, p)
	}
	pr := o.gh.pulls["me/b"]
	if len(o.gh.pulls) != 2 || pr.Head != "frip/setup-2026-12-25-1" || !strings.HasPrefix(pr.Title, "chore: frip setup: add ") {
		t.Errorf("pulls = %+v", o.gh.pulls)
	}
	wants(t, pr.Body, "From `frip setup`:", "make/go version 2", "docs/contributing version 1")
	without, ok := plans[0].DoWithout()
	if !ok || !strings.Contains(without.Brief, "make/go") || !strings.Contains(without.Brief, "agents/go") {
		t.Errorf("without = %+v", without)
	}
}
