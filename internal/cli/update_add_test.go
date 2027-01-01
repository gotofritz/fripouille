package cli

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gotofritz/fripouille/internal/pulls"
)

// answer runs frip update on a terminal where the user types answers; without
// any there is no terminal.
func (e updateEnv) answer(t *testing.T, g *fakePulls, cwd, answers string, args ...string) (stdout, stderr string, err error) {
	t.Helper()
	cmd := newUpdateCmd(updateDeps{
		confirmer: newTerminalConfirmer,
		terminal:  func(io.Reader, io.Writer) bool { return answers != "" },
		getwd:     func() (string, error) { return cwd, nil },
		now:       func() time.Time { return time.Date(2026, 12, 25, 9, 0, 0, 0, time.UTC) },
		github:    func() pulls.GitHub { return g },
		sleep:     sleep,
	})
	var out, errOut bytes.Buffer
	cmd.SetIn(strings.NewReader(answers))
	cmd.SetOut(&out)
	cmd.SetErr(&errOut)
	cmd.SetArgs(args)
	err = cmd.Execute()
	return out.String(), errOut.String(), err
}

// newAddEnv is newUpdateEnv whose store has units that a lacks.
func newAddEnv(t *testing.T) updateEnv {
	t.Helper()
	e := newUpdateEnv(t)
	addUnits(t, e)
	return e
}

// newAddPullsEnv is the same with two repositories on GitHub.
func newAddPullsEnv(t *testing.T) updateEnv {
	t.Helper()
	e := newPullsEnv(t)
	addUnits(t, e)
	return e
}

// change commits a file of the instance, here and on GitHub.
func (e updateEnv) change(t *testing.T, p, content string) {
	t.Helper()
	put(t, e.inst, p, content)
	gitT(t, e.inst, "add", ".")
	gitT(t, e.inst, "commit", "-q", "-m", "change")
	gitT(t, e.inst, "push", "-q", "origin", "HEAD:main")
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

const currentYML = "components:\n  .: { tags: [cli] }\nsynced:\n  .:\n    make/go: { version: 2, path: mk/go.mk }\n    github/pr-title: { version: 1, path: .github/workflows/pr-title.yml }\n" +
	"not_needed:\n  .: [docs/readme, docs/user-guide, docs/developer-guide, tooling/dependabot, tooling/gitignore, make/common, github/settings]\n"

// @openspec update#piped-output
// @openspec update#unit-to-add
// @openspec update#makefile-there
func TestUpdate_addPiped(t *testing.T) {
	e := newAddEnv(t)
	stdout, stderr, err := e.answer(t, nil, e.inst, "")
	if err != nil {
		t.Fatal(err)
	}
	wantLines(t, stdout, "a/.: make/go 1 -> 2: merged\n", "a/.: github/pr-title: added, version 1\n", "a/.: make/common: added, version 1\n",
		"adds a first .gitignore", "+# all tests", "+    github/pr-title: {version: 1", "Makefile is yours", "include mk/common.mk")
	wantLines(t, stderr, "plan only", "--yes")
	for _, not := range []string{"name: PR title", "+.env", "[x]"} {
		if strings.Contains(stdout+stderr, not) {
			t.Errorf("shows %q:\n%s", not, stdout)
		}
	}
	if b := e.branches(t); b != "" {
		t.Errorf("branches = %q, want none", b)
	}
}

// @openspec strand-agents#import-added
func TestUpdate_importInDiff(t *testing.T) {
	e := newUpdateEnv(t)
	addVersion(t, e, 1, map[string]map[string][]byte{"agents/go": {".agents/rules/go.md": []byte("go\n")}})
	put(t, e.inst, "AGENTS.md", "@.agents/rules/tdd.md\n")
	gitT(t, e.inst, "add", ".")
	gitT(t, e.inst, "commit", "-q", "-m", "agents")
	stdout, _, err := e.answer(t, nil, e.inst, "", "agents")
	if err != nil {
		t.Fatal(err)
	}
	wantLines(t, stdout, "adds @.agents/rules/go.md to AGENTS.md, and changes no other line", "+@.agents/rules/go.md")
}

// @openspec update#one-repository
// @openspec update#one-unticked
// @openspec update#update-and-not-needed
// @openspec update#next-time
func TestUpdate_choose(t *testing.T) {
	e := newAddEnv(t)
	stdout, stderr, err := e.answer(t, nil, e.inst, "1\n\ny\n")
	if err != nil {
		t.Fatal(err)
	}
	wantLines(t, stderr, "a: updates make/go 1 -> 2\n  [x]  1  github/pr-title    adds version 1\n  [x]  2  make/common        adds version 1\n  [x]  3  tooling/gitignore  adds version 1\n",
		"(run with --yes to skip this step)", "  [ ]  1  github/pr-title    recorded as not needed\n  [x]  2", "Create the update branch in a? [y/N]")
	if list, question := strings.Index(stderr, "[ ]  1"), strings.Index(stderr, "Create"); list > question {
		t.Errorf("asks before the list: %s", stderr)
	}
	wantLines(t, stdout, "a/.: github/pr-title: recorded as not needed\n", "a/.: make/common: added, version 1\n", "created branch frip/update-2026-12-25-1")
	yml := gitT(t, e.inst, "show", "frip/update-2026-12-25-1:.fripouille.yml")
	wantLines(t, yml, "tooling/dependabot, github/pr-title]", "make/go: {version: 2", "make/common")
	if n := strings.TrimSpace(gitT(t, e.inst, "rev-list", "--count", "HEAD..frip/update-2026-12-25-1")); n != "1" {
		t.Errorf("%s commits, want 1", n)
	}

	gitT(t, e.inst, "merge", "-q", "--ff-only", "frip/update-2026-12-25-1")
	stdout, stderr, err = e.answer(t, nil, e.inst, "\n")
	if err != nil || stderr != "" {
		t.Errorf("after the merge: %s, %v", stderr, err)
	}
	wantLines(t, stdout, "a: nothing to update\n")
}

// @openspec update#only-updates
func TestUpdate_noList(t *testing.T) {
	for name, tt := range map[string]struct {
		args   []string
		answer string
	}{"only updates": {[]string{"make", "go"}, "n\n"}, "yes": {[]string{"--yes"}, "n\n"}} {
		e := newAddEnv(t)
		_, stderr, err := e.answer(t, nil, e.inst, tt.answer, tt.args...)
		if err != nil || strings.Contains(stderr, "[x]") {
			t.Errorf("%s: %s, %v", name, stderr, err)
		}
	}
}

func TestUpdate_chooseBreaksOff(t *testing.T) {
	e := newAddEnv(t)
	_, stderr, err := e.answer(t, nil, e.inst, "1\n")
	if err != nil {
		t.Fatal(err)
	}
	wantLines(t, stderr, "nothing changed\n")
	if strings.Contains(stderr, "[y/N]") || e.branches(t) != "" {
		t.Errorf("went on: %s", stderr)
	}
}

// Without the unit in the top folder, the one in it lacks it: the user has not
// seen that one yet.
func TestUpdate_chooseAgain(t *testing.T) {
	e := newAddEnv(t)
	put(t, e.inst, "tools/go.mod", "module tools\n")
	put(t, e.inst, "tools/main.go", "package main\n")
	put(t, e.inst, "tools/Makefile", "x:\n")
	yml := strings.Replace(gitT(t, e.inst, "show", "HEAD:.fripouille.yml"), "components:\n", "components:\n  tools: {}\n", 1)
	put(t, e.inst, ".fripouille.yml", yml)
	gitT(t, e.inst, "add", ".")
	gitT(t, e.inst, "commit", "-q", "-m", "tools")
	_, stderr, err := e.answer(t, nil, e.inst, "1\n\n\nn\n", "make", "common")
	if err != nil {
		t.Fatal(err)
	}
	wantLines(t, stderr, "a:\n  [x]  1  make/common  adds version 1\n", "a:\n  [ ]  1  make/common           recorded as not needed\n  [x]  2  make/common in tools  adds version 1\n")
}

// @openspec update#updates-and-additions
// @openspec update#agreeing-once
// @openspec update#first-block
func TestUpdatePR_choose(t *testing.T) {
	e := newAddPullsEnv(t)
	e.change(t, ".github/workflows/pr-title.yml", "name: PR title\n")
	e.change(t, ".fripouille.yml", strings.Replace(currentYML, "version: 2", "version: 1", 1))
	g := &fakePulls{}
	stdout, stderr, err := e.answer(t, g, e.cwd, "\ny\n", "--pr")
	if err != nil {
		t.Fatal(err)
	}
	wantLines(t, stderr, "a: updates make/go 1 -> 2\nb: updates make/go 1 -> 2\n  [x]  1  github/pr-title",
		"Open a pull request in me/a, me/b? me/a merges by itself when its checks pass; me/b stays open for you. [y/N]")
	wantLines(t, stdout, "b's pull request stays open for you: ",
		"a: opened https://github.com/me/a/pull/7\n    ✅ merges when its checks pass\n", "b: opened https://github.com/me/b/pull/7\n    left open: ")
	if len(g.opened) != 2 || len(g.merged) != 1 || strings.Count(stderr, "[y/N]") != 1 {
		t.Errorf("opened %v, merged %v, asked %s", g.opened, g.merged, stderr)
	}
}

// @openspec update#a-whole-repository
// @openspec update#declining
func TestUpdatePR_wholeRepository(t *testing.T) {
	e := newAddPullsEnv(t)
	g := &fakePulls{}
	stdout, stderr, err := e.answer(t, g, e.cwd, "B\n\nn\n", "--pr")
	if err != nil {
		t.Fatal(err)
	}
	wantLines(t, stderr, "b: updates make/go 1 -> 2\n  [ ]  4  github/pr-title    recorded as not needed\n  [ ]  5  make/common        recorded as not needed\n  [ ]  6")
	wantLines(t, stdout, "b/.: make/common: recorded as not needed\n", "a/.: make/common: added, version 1\n")
	if len(g.opened) != 0 {
		t.Errorf("opened %v", g.opened)
	}
}

func TestPullsQuestion(t *testing.T) {
	for want, tt := range map[string]struct{ merges, open []string }{
		"Open a pull request in a? It merges by itself when its checks pass. [y/N] ":                                         {[]string{"a"}, nil},
		"Open a pull request in a, b? They merge by themselves when their checks pass. [y/N] ":                               {[]string{"a", "b"}, nil},
		"Open a pull request in a? It stays open for you. [y/N] ":                                                            {nil, []string{"a"}},
		"Open a pull request in a, b? They stay open for you. [y/N] ":                                                        {nil, []string{"a", "b"}},
		"Open a pull request in a, b, c, d? a, b merge by themselves when their checks pass; c, d stay open for you. [y/N] ": {[]string{"a", "b"}, []string{"c", "d"}},
	} {
		if got := pullsQuestion(tt.merges, tt.open); got != want {
			t.Errorf("question = %q, want %q", got, want)
		}
	}
}

// @openspec update#not-provisioned-yet
func TestUpdate_notProvisioned(t *testing.T) {
	e := newAddPullsEnv(t)
	e.change(t, ".github/workflows/pr-title.yml", "name: PR title\n")
	e.change(t, "mk/go.mk", updV2)
	e.change(t, ".fripouille.yml", currentYML)
	stdout, _, err := e.answer(t, &fakePulls{}, e.cwd, "", "--pr", "--yes")
	if err != nil {
		t.Fatal(err)
	}
	wantLines(t, stdout, "github/settings is missing in b: run frip provision there\n")
	if n := strings.Count(stdout, "frip provision"); n != 1 {
		t.Errorf("said %d times:\n%s", n, stdout)
	}
}

// @openspec update#one-strand
// @openspec update#unknown-unit
func TestUpdate_arguments(t *testing.T) {
	e := newAddEnv(t)
	stdout, _, err := e.answer(t, nil, e.inst, "", "github")
	if err != nil {
		t.Fatal(err)
	}
	wantLines(t, stdout, "a/.: github/pr-title: added, version 1\n")
	if strings.Contains(stdout, ": make/") {
		t.Errorf("another strand: %s", stdout)
	}
	for want, args := range map[string][]string{
		`unknown strand "docker"`:    {"docker"},
		"ci is not a unit":           {"github", "ci"},
		"run frip provision":         {"github", "settings"},
		"--component is for one":     {"make", "--component", "ui", "--all"},
		"at most 2 arg":              {"make", "go", "x"},
		"ui is not a component":      {"make", "--component", "ui"},
		"belongs to the whole repos": {"github", "pr-title", "--component", "ui"},
	} {
		if _, _, err := e.answer(t, nil, e.inst, "", args...); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("update %v: error = %v, want %q", args, err, want)
		}
	}
}

// @openspec update#one-unit-everywhere
// @openspec update#unit-adopted-today
func TestUpdatePR_oneUnitEverywhere(t *testing.T) {
	e := newAddPullsEnv(t)
	addVersion(t, e, 2, map[string]map[string][]byte{"github/pr-title": {".github/workflows/pr-title.yml": []byte("name: Title\n")}})
	e.change(t, ".github/workflows/pr-title.yml", "name: PR title\n")
	e.change(t, ".fripouille.yml", strings.Replace(currentYML, "make/go: { version: 2", "make/go: { version: 1", 1))
	g := &fakePulls{}
	stdout, _, err := e.answer(t, g, e.cwd, "", "github", "pr-title", "--pr", "--yes")
	if err != nil {
		t.Fatal(err)
	}
	wantLines(t, stdout, "a/.: github/pr-title 1 -> 2: merged\n", "b/.: github/pr-title: added, version 2\n")
	if len(g.opened) != 2 || strings.Contains(stdout, ": make/") {
		t.Errorf("opened %v:\n%s", g.opened, stdout)
	}
}
