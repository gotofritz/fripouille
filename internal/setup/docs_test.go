package setup_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/gotofritz/fripouille/internal/setup"
)

const (
	sharedContributing = "# Contributing\n\nStart with the problem.\n"
	sharedLicense      = "MIT License\n"
)

func (e *env) docsUnits(t *testing.T) {
	t.Helper()
	e.version(t, "docs/contributing", 1, map[string]string{"CONTRIBUTING.md": sharedContributing})
	e.version(t, "docs/license", 1, map[string]string{"LICENSE": sharedLicense})
}

// planDocs is the setup's plan in a repository with files.
func planDocs(t *testing.T, repo string, files map[string]string) (*online, setup.Plan) {
	t.Helper()
	o := newOnline(t)
	o.docsUnits(t)
	return o, plan(t, o.options(t, "docs", o.repo(t, repo, files)))
}

func TestMake_docsOfANewProject(t *testing.T) {
	e := newEnv(t)
	e.docsUnits(t)
	dir := e.repo(t, "api", goRepo(nil))
	p := plan(t, e.options(t, "docs", dir))
	wants(t, describe(p), "add docs/contributing version 1 and docs/license version 1", "with a first README.md, docs/developer-guide.md and docs/user-guide.md")
	if len(p.Leave) != 0 {
		t.Errorf("left to the user: %+v", p.Leave)
	}
	apply(t, p)
	const branch = "frip/setup-docs"
	for _, f := range []string{"CONTRIBUTING.md", "LICENSE", "README.md", "docs/developer-guide.md", "docs/user-guide.md"} {
		if !slices.Contains(files(t, dir, branch), f) {
			t.Errorf("the branch has no %s", f)
		}
	}
	wants(t, git(t, dir, "show", branch+":README.md"), "# api\n", "(CONTRIBUTING.md)", "(LICENSE)", "(docs/developer-guide.md)", "(docs/user-guide.md)", "(../../releases)")
	git(t, dir, "merge", "-q", "--ff-only", branch)
	e.wantCurrent(t, "api", "docs", "contributing", "license")
	if p := plan(t, e.options(t, "docs", dir)); len(p.Steps)+len(p.Leave)+len(p.Notes) != 0 {
		t.Errorf("again: %s", describe(p))
	}
}

func TestPull_docsOwnReadme(t *testing.T) {
	const own = "# podcast\n"
	o, p := planDocs(t, "podcast-creator", goRepo(map[string]string{"README.md": own, "docs/user-guide.md": "# Guide\n"}))
	if pull := open(t, p); pull.LeaveOpen == "" {
		t.Error("the pull request merges by itself")
	}
	if got := o.show(t, "podcast-creator", "README.md"); got != own {
		t.Errorf("README.md = %q, want it unchanged", got)
	}
	wants(t, o.gh.pulls["me/podcast-creator"].Body, "README.md is yours", "left for you",
		"(CONTRIBUTING.md)", "(LICENSE)", "(docs/developer-guide.md)", "(docs/user-guide.md)", "(../../releases)")
}

func TestPull_docsOwnLicense(t *testing.T) {
	const theirs = "MIT License\n\nCopyright (c) 2022 Someone Else\n"
	for _, file := range []string{"LICENSE", "LICENSE.md"} {
		t.Run(file, func(t *testing.T) {
			o, p := planDocs(t, "blog", goRepo(map[string]string{file: theirs}))
			if strings.Contains(describe(p), "docs/license") {
				t.Errorf("plan = %s", describe(p))
			}
			open(t, p)
			if got := o.show(t, "blog", file); got != theirs {
				t.Errorf("%s = %q, want it unchanged", file, got)
			}
			if yml := o.show(t, "blog", ".fripouille.yml"); strings.Contains(yml, "docs/license") || !strings.Contains(yml, "docs/contributing") {
				t.Errorf(".fripouille.yml = %s", yml)
			}
			if tree := o.show(t, "blog", ""); file != "LICENSE" && strings.Contains(tree, "LICENSE\n") {
				t.Errorf("a second licence was added:\n%s", tree)
			}
		})
	}
}

func TestMake_docsLicenseByName(t *testing.T) {
	e := newEnv(t)
	e.docsUnits(t)
	opts := e.options(t, "docs", e.repo(t, "blog", goRepo(map[string]string{"LICENSE": "theirs\n"})))
	opts.Unit = "license"
	wants(t, strings.Join(plan(t, opts).Notes, "\n"), "LICENSE", "never replaces a licence")
}

func TestPull_docsOwnContributing(t *testing.T) {
	o, p := planDocs(t, "timbuktu", goRepo(map[string]string{"CONTRIBUTING.md": "# Set up like this\n"}))
	wants(t, describe(p), "replacing CONTRIBUTING.md")
	if pull := open(t, p); pull.LeaveOpen == "" {
		t.Error("the pull request merges by itself")
	}
	if got := o.show(t, "timbuktu", "CONTRIBUTING.md"); got != sharedContributing {
		t.Errorf("CONTRIBUTING.md = %q", got)
	}
	wants(t, o.show(t, "timbuktu", ".fripouille.yml"), "docs/contributing: {version: 1, path: CONTRIBUTING.md}")
	wants(t, o.gh.pulls["me/timbuktu"].Body, "docs/developer-guide.md", "git show HEAD~1:CONTRIBUTING.md")
}

func TestPull_docsSameContributing(t *testing.T) {
	_, p := planDocs(t, "timbuktu", goRepo(map[string]string{"CONTRIBUTING.md": sharedContributing}))
	if strings.Contains(describe(p), "HEAD~1") {
		t.Errorf("plan = %s", describe(p))
	}
}

func TestMake_docsNotNeeded(t *testing.T) {
	e := newEnv(t)
	e.docsUnits(t)
	repo := goRepo(nil)
	repo[".fripouille.yml"] = "components: {}\nnot_needed:\n  .: [docs/user-guide, docs/screenshot]\n"
	dir := e.repo(t, "template", repo)
	apply(t, plan(t, e.options(t, "docs", dir)))
	if slices.Contains(files(t, dir, "frip/setup-docs"), "docs/user-guide.md") {
		t.Error("the user guide was started")
	}
}
