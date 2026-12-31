package cli

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gotofritz/fripouille/internal/hcp"
	"github.com/gotofritz/fripouille/internal/setup"
)

// ready answers for repositories that lack only the files of the settings.
func (e *setupEnv) ready(t *testing.T) {
	t.Helper()
	answers := map[string]string{
		"rulesets":  `[]`,
		"variables": `{"variables":[{"name":"TF_CLOUD_ORGANIZATION","value":"my-org"},{"name":"TF_WORKSPACE","value":"ws"}]}`,
		"secrets":   `{"secrets":[{"name":"TF_API_TOKEN"},{"name":"TF_GITHUB_TOKEN"}]}`,
	}
	for _, r := range []string{"a", "b"} {
		answers["repos/me/"+r] = `{"private":false,"default_branch":"main","permissions":{"admin":true}}`
	}
	fakeGH(t, answers)
	e.hcp = func() (setup.HCP, error) { return localWorkspace{}, nil }
}

// localWorkspace is an HCP Terraform with every workspace in Local mode.
type localWorkspace struct{ setup.HCP }

func (localWorkspace) Organizations(context.Context) ([]string, error) {
	return []string{"my-org"}, nil
}

func (localWorkspace) Workspace(context.Context, string, string) (*hcp.Workspace, error) {
	return &hcp.Workspace{ID: "ws-1", Mode: hcp.ModeLocal}, nil
}

func TestSetupPR_one(t *testing.T) {
	e := newSetupPullsEnv(t)
	e.cwd = e.inst
	stdout, stderr, err := e.run(t, "y\n", "make", "--pr")
	if err != nil {
		t.Fatal(err)
	}
	wantLines(t, stdout, "me/a: this will\n  add make/common version 1 in a pull request\n", "    it stays open for you: ", "include mk/common.mk")
	wantLines(t, stderr, "Go ahead? [y/N]", "opened https://github.com/me/a/pull/7\n    left open: its description says")
	if len(e.pulls.opened) != 1 || len(e.pulls.merged) != 0 || e.branches(t) != "" {
		t.Errorf("opened %v, merged %v, local branches %q", e.pulls.opened, e.pulls.merged, e.branches(t))
	}

	e.pulls.open = []string{"https://github.com/me/a/pull/7"}
	stdout, stderr, err = e.run(t, "y\n", "make", "--pr")
	if err != nil || strings.Contains(stderr, "Go ahead") {
		t.Errorf("again: stderr = %s, error = %v", stderr, err)
	}
	wantLines(t, stdout, "me/a: skipped: a pull request from frip is still open: https://github.com/me/a/pull/7\n")
}

func TestSetupPR_mergesByItself(t *testing.T) {
	e := newSetupPullsEnv(t)
	e.cwd = e.inst
	put(t, e.inst, "Makefile", "include mk/*.mk\n")
	gitT(t, e.inst, "commit", "-q", "-am", "all")
	gitT(t, e.inst, "push", "-q", "origin", "HEAD:main")
	stdout, stderr, err := e.run(t, "", "make", "--pr", "--yes")
	if err != nil {
		t.Fatal(err)
	}
	wantLines(t, stdout, "it merges by itself when its required checks pass")
	wantLines(t, stderr, "    ✅ merges when its checks pass\n")
	if len(e.pulls.merged) != 1 {
		t.Errorf("merged %v", e.pulls.merged)
	}
}

func TestSetupPR_all(t *testing.T) {
	for _, answers := range []string{"", "\nn\n"} {
		e := newSetupPullsEnv(t)
		e.ready(t)
		stdout, _, err := e.run(t, answers, "github", "--pr")
		if err != nil {
			t.Fatal(err)
		}
		wantLines(t, stdout, "scope: every instance under ", "me/a: this will\n", "me/b: this will\n")
		if len(e.pulls.opened) != 0 {
			t.Errorf("answer %q opened %v", answers, e.pulls.opened)
		}
	}

	// Inside an instance, --all does the same.
	e := newSetupPullsEnv(t)
	e.ready(t)
	e.cwd = e.inst
	_, stderr, err := e.run(t, "y\n", "github", "--pr", "--all")
	if err != nil {
		t.Fatal(err)
	}
	wantLines(t, stderr, "Open a pull request in me/a, me/b? [y/N]", "me/a: opened https://github.com/me/a/pull/7\n    left open: ", "me/b: opened https://github.com/me/b/pull/7\n    left open: merging it applies the settings")
	if strings.Count(stderr, "[y/N]") != 1 || len(e.pulls.opened) != 2 {
		t.Errorf("opened %v; stderr = %s", e.pulls.opened, stderr)
	}

	e.pulls.open = []string{"u"}
	stdout, _, err := e.run(t, "y\n", "github", "--pr", "--all")
	if err != nil {
		t.Error(err)
	}
	wantLines(t, stdout, "me/a: skipped: ", "me/b: skipped: ")
}

func TestSetupPR_toolingEverywhere(t *testing.T) {
	e := newSetupPullsEnv(t)
	_, stderr, err := e.run(t, "\ny\n", "tooling", "--pr")
	if err != nil {
		t.Fatal(err)
	}
	wantLines(t, stderr, "me/a  adds tooling/gitignore", "me/b  adds tooling/gitignore", "me/a: opened https://github.com/me/a/pull/7\n    left open: look at the first .gitignore")
	if len(e.pulls.opened) != 2 {
		t.Errorf("opened %v", e.pulls.opened)
	}
}

func TestSetupPR_componentsEverywhere(t *testing.T) {
	e := newSetupPullsEnv(t)
	put(t, e.inst, ".fripouille.yml", "components: {}\nsynced:\n  .:\n    make/go: { version: 1, path: mk/go.mk }\nnot_needed:\n  .: [make/common]\n")
	put(t, e.inst, "tools/Makefile", "x:\n")
	put(t, e.inst, "tools/go.mod", "module tools\n")
	put(t, e.inst, "tools/main.go", "package main\n")
	gitT(t, e.inst, "add", ".")
	gitT(t, e.inst, "commit", "-q", "-m", "tools")
	gitT(t, e.inst, "push", "-q", "origin", "HEAD:main")
	stdout, stderr, err := e.run(t, "\ny\n", "make", "--pr")
	if err != nil {
		t.Fatal(err)
	}
	wantLines(t, stderr, "me/a  adds make/common in tools", "Open a pull request in me/a")
	wantLines(t, stdout, "tools/Makefile is yours", "include mk/common.mk")
}

func TestSetup_helpSaysWhichComponents(t *testing.T) {
	e := newSetupEnv(t)
	stdout, _, err := e.run(t, "", "--help")
	if err != nil {
		t.Fatal(err)
	}
	wantLines(t, stdout, "For make and tooling it covers every component", "of the only component to set up, for make and tooling (default: all of them)", "frip setup make --pr")
	if strings.Contains(stdout, "the top folder of each") {
		t.Errorf("help = %s", stdout)
	}
}

func TestSetupPR_failures(t *testing.T) {
	e := newSetupPullsEnv(t)
	e.ready(t)
	e.pulls.refusePull = map[string]bool{"me/a": true}
	_, stderr, err := e.run(t, "", "github", "--pr", "--yes")
	if err == nil || !strings.Contains(err.Error(), "not set up: me/a") {
		t.Errorf("error = %v", err)
	}
	wantLines(t, stderr, "me/a: failed: ", "https://github.com/me/a/compare/main...frip/setup-github-2026-12-25-1", "me/b: opened ")

	e = newSetupPullsEnv(t)
	e.ready(t)
	gitT(t, e.inst, "remote", "set-url", "origin", "git@github.com:me/gone.git")
	stdout, stderr, err := e.run(t, "", "github", "--pr", "--yes")
	if err == nil || !strings.Contains(err.Error(), "not set up: me/gone") {
		t.Errorf("error = %v", err)
	}
	wantLines(t, stdout, "me/gone: failed: ")
	wantLines(t, stderr, "me/b: opened ")

	e.pulls.signedOut = errors.New("run gh auth login")
	if _, _, err := e.run(t, "", "github", "--pr", "--yes"); !errors.Is(err, e.pulls.signedOut) {
		t.Errorf("signed out: %v", err)
	}
}

func TestSetupPR_nothingToAdd(t *testing.T) {
	e := newSetupPullsEnv(t)
	e.ready(t)
	yml := "components: {}\nsynced:\n  .:\n    github/settings: { version: 1, path: infra/modules/repository/main.tf }\n" +
		"    github/pr-title: { version: 1, path: .github/workflows/pr-title.yml }\n"
	put(t, e.inst, ".fripouille.yml", yml)
	put(t, e.inst, ".github/workflows/pr-title.yml", "name: PR title\n")
	put(t, e.inst, "infra/modules/repository/main.tf", "resource {}\n")
	put(t, e.inst, "infra/main.tf", "module \"a\" {}\n")
	gitT(t, e.inst, "add", ".")
	gitT(t, e.inst, "commit", "-q", "-m", "settings")
	gitT(t, e.inst, "push", "-q", "origin", "HEAD:main")
	stdout, _, err := e.run(t, "", "github", "--pr")
	if err != nil {
		t.Fatal(err)
	}
	wantLines(t, stdout, "nothing to add in 1 of 2\n")
	if strings.Contains(stdout, "me/a") {
		t.Errorf("a is mentioned: %s", stdout)
	}
}

func TestSetupPR_misuse(t *testing.T) {
	e := newSetupPullsEnv(t)
	for want, args := range map[string][]string{
		"--all needs --pr":               {"github", "--all"},
		"--component is for one repo":    {"make", "--pr", "--component", "x"}, // in the root
		"--component is for one":         {"tooling", "--all", "--pr", "--component", "x"},
		"--renew is for one repository":  {"github", "--all", "--pr", "--renew"},
		"--org is for one repository":    {"github", "--pr", "--org", "x"}, // in the root
		"not inside an instance (a repo": {"github"},
	} {
		if _, _, err := e.run(t, "", args...); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("setup %v: error = %v, want %q", args, err, want)
		}
	}
}

func put(t *testing.T, dir, p, content string) {
	t.Helper()
	full := filepath.Join(dir, p)
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(full, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestSetupPR_choose(t *testing.T) {
	add := ": this will\n  add github/pr-title version 1 in a pull request\n"
	record := ": this will\n  record github/pr-title as not needed in a pull request\n"
	for answers, want := range map[string]struct{ a, b, question string }{
		"\ny\n":       {add, add, "Open a pull request in me/a, me/b? [y/N]"},
		"2\n\ny\n":    {add, record, "Open a pull request in me/a, and one that records what is not needed in me/b? [y/N]"},
		"none\n\ny\n": {record, record, "Open a pull request that records what is not needed in me/a, me/b? [y/N]"},
	} {
		e := newSetupPullsEnv(t)
		stdout, stderr, err := e.run(t, answers, "github", "pr-title", "--pr")
		if err != nil {
			t.Fatal(err)
		}
		wantLines(t, stdout, "me/a"+want.a, "me/b"+want.b)
		wantLines(t, stderr, "[x]  1  me/a", "[x]  2  me/b", want.question, "me/a: opened https://github.com/me/a/pull/7\n    ✅ merges when its checks pass\nme/b: opened https://github.com/me/b/pull/7\n    ✅ merges when its checks pass\n")
		if len(e.pulls.opened) != 2 {
			t.Errorf("answers %q opened %v", answers, e.pulls.opened)
		}
	}
}

// Until the user says yes, nothing is recorded either.
func TestSetupPR_changedMind(t *testing.T) {
	for answers, want := range map[string]string{"2\n": "nothing chosen, nothing changed\n", "2\n\nn\n": "[ ]  2  me/b  records github/pr-title as not needed\n"} {
		e := newSetupPullsEnv(t)
		_, stderr, err := e.run(t, answers, "github", "pr-title", "--pr")
		if err != nil {
			t.Fatal(err)
		}
		wantLines(t, stderr, want)
		if len(e.pulls.opened) != 0 {
			t.Errorf("answers %q opened %v", answers, e.pulls.opened)
		}
	}
}

// A repository that lacks no unit has nothing to record.
func TestSetupPR_untickedWithoutUnit(t *testing.T) {
	e := newSetupPullsEnv(t)
	e.ready(t)
	put(t, e.inst, ".fripouille.yml", "components: {}\nsynced:\n  .:\n    github/settings: { version: 1, path: infra/modules/repository/main.tf }\n")
	put(t, e.inst, "infra/modules/repository/main.tf", "resource {}\n")
	gitT(t, e.inst, "add", ".")
	gitT(t, e.inst, "commit", "-q", "-m", "settings")
	gitT(t, e.inst, "push", "-q", "origin", "HEAD:main")
	_, stderr, err := e.run(t, "none\n\nn\n", "github", "settings", "--pr")
	if err != nil {
		t.Fatal(err)
	}
	wantLines(t, stderr, "[ ]  1  me/a  left alone: it lacks no unit", "that records what is not needed in me/b? [y/N]")
}

func TestSetupPR_noList(t *testing.T) {
	// One repository declares it does without, and --all honours that.
	e := newSetupPullsEnv(t)
	put(t, e.inst, ".fripouille.yml", "components: {}\nnot_needed:\n  .: [github/pr-title]\n")
	gitT(t, e.inst, "commit", "-q", "-am", "without")
	gitT(t, e.inst, "push", "-q", "origin", "HEAD:main")
	stdout, stderr, err := e.run(t, "\n\n", "github", "pr-title", "--pr")
	if err != nil {
		t.Fatal(err)
	}
	wantLines(t, stderr, "[x]  1  me/b", "me/a", "not_needed")
	if strings.Contains(stderr, "]  2") || strings.Contains(stdout, "me/a") {
		t.Errorf("stdout = %s, stderr = %s", stdout, stderr)
	}
	for _, args := range [][]string{{"--all"}, {"--yes"}} {
		e.pulls.opened = nil
		_, stderr, err := e.run(t, "n\n", append([]string{"github", "pr-title", "--pr"}, args...)...)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(stderr, "[x]") {
			t.Errorf("%v shows the list: %s", args, stderr)
		}
		if args[0] == "--all" {
			wantLines(t, stderr, "Open a pull request in me/b? [y/N]")
		}
	}

	// Nothing to choose from.
	e.pulls.open = []string{"https://github.com/me/b/pull/7"}
	stdout, stderr, err = e.run(t, "\n", "github", "pr-title", "--pr")
	if err != nil || strings.Contains(stderr, "--all") {
		t.Errorf("stderr = %s, error = %v", stderr, err)
	}
	wantLines(t, stdout, "me/b: skipped: ")
}

func TestSetupPR_chooseWithFailure(t *testing.T) {
	e := newSetupPullsEnv(t)
	gitT(t, e.inst, "remote", "set-url", "origin", "git@github.com:me/gone.git")
	_, stderr, err := e.run(t, "\ny\n", "github", "pr-title", "--pr")
	if err == nil || !strings.Contains(err.Error(), "not set up: me/gone") {
		t.Errorf("error = %v", err)
	}
	wantLines(t, stderr, "[x]  1  me/b", "me/gone", "me/b: opened ")
}
