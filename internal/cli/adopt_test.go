package cli

import (
	"bytes"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gotofritz/fripouille/internal/gitx"
	"github.com/gotofritz/fripouille/internal/pulls"
	"github.com/gotofritz/fripouille/internal/store"
)

func runAdopt(t *testing.T, cwd string, args ...string) (stderr string, err error) {
	t.Helper()
	return runAdoptWith(t, cwd, nil, nil, args...)
}

// runAdoptWith runs adopt on g. c answers its question; nil is no terminal.
func runAdoptWith(t *testing.T, cwd string, g pulls.GitHub, c *confirmAnswers, args ...string) (output string, err error) {
	t.Helper()
	cmd := newAdoptCmd(updateDeps{
		confirmer: func(io.Reader, io.Writer) confirmer { return c },
		terminal:  func(io.Reader, io.Writer) bool { return c != nil },
		getwd:     func() (string, error) { return cwd, nil },
		now:       func() time.Time { return time.Date(2026, 12, 26, 12, 0, 0, 0, time.UTC) },
		github:    func() pulls.GitHub { return g },
		sleep:     sleep,
	})
	var out, errOut bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(&errOut)
	cmd.SetArgs(args)
	err = cmd.Execute()
	return errOut.String() + out.String(), err
}

// includeRepo makes a committed instance with mk/go.mk at dir.
func includeRepo(t *testing.T, dir string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Join(dir, "mk"), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "mk", "go.mk"), []byte("test:\n\tgo test ./...\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	instanceRepo(t, dir, "include mk/go.mk\nseed-db:\n\tgo run ./seed\n")
}

func TestAdopt(t *testing.T) {
	e := newEnv(t)
	dir := filepath.Join(e.root, "api")
	includeRepo(t, dir)

	out, err := runAdopt(t, dir, "make", "go")
	if err != nil {
		t.Fatalf("adopt error = %v", err)
	}
	if !strings.Contains(out, "make/go") || !strings.Contains(out, "version 1") || !strings.Contains(out, ".fripouille.yml") {
		t.Errorf("output = %q", out)
	}
	e.storeClean(t)
	if h := e.hub(t); h.Units["make/go"].Latest() != 1 {
		t.Errorf("hub units = %+v", h.Units)
	}
	status, _ := exec.Command("git", "-C", dir, "status", "--porcelain").Output()
	if strings.TrimSpace(string(status)) != "M .fripouille.yml" {
		t.Errorf("repository status = %q", status)
	}

	out, err = runAdopt(t, dir, "make", "go")
	if err != nil || !strings.Contains(out, "already") {
		t.Errorf("second adopt: %q, %v; want it to say the version is already canonical", out, err)
	}
	if _, err := runAdopt(t, dir, "make", "seed-db"); err == nil || !strings.Contains(err.Error(), "not a shared include") {
		t.Errorf("local target: error = %v", err)
	}
	for _, args := range [][]string{nil, {"test"}, {"make", "go", "lint"}, {"make/go", "lint"}, {"make", "go", "github/audit-go"}, {"make", "extension/typescript"}} {
		if _, err := runAdopt(t, dir, args...); err == nil {
			t.Errorf("adopt %v: want an error", args)
		}
	}
	if _, err := runAdopt(t, dir, "skill", "go"); err == nil || !strings.Contains(err.Error(), "skill") || !strings.Contains(err.Error(), "make") {
		t.Errorf("unknown strand: error = %v, want one naming skill and make", err)
	}
	if _, err := runAdopt(t, dir, "make", "go", "--component", "nope"); err == nil {
		t.Error("unknown component: want an error")
	}
}

func TestAdopt_notAToolingUnit(t *testing.T) {
	e := newEnv(t)
	dir := filepath.Join(e.root, "api")
	includeRepo(t, dir)
	_, err := runAdopt(t, dir, "tooling", "prettier")
	if err == nil || !strings.Contains(err.Error(), "its units are browser-extension, dependabot, eslint, gitignore, golangci-lint, pre-commit, ruff, swift-format, swiftlint and typescript") {
		t.Errorf("error = %v, want the units named", err)
	}
	e.storeClean(t)
	if out, err := exec.Command("git", "-C", dir, "status", "--porcelain").Output(); err != nil || len(out) != 0 {
		t.Errorf("repository status = %q, %v", out, err)
	}
	if h := e.hub(t); len(h.Units) != 0 {
		t.Errorf("hub units = %+v", h.Units)
	}
}

func TestAdopt_thenStatus(t *testing.T) {
	e := newEnv(t)
	dir := filepath.Join(e.root, "api")
	includeRepo(t, dir)
	if _, err := runAdopt(t, dir, "make", "go"); err != nil {
		t.Fatal(err)
	}
	stdout, _, err := runStatus(t, dir, "--root", e.root, "--verbose")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(stdout, "unit: make/go") || !strings.Contains(stdout, "state: current") {
		t.Errorf("status does not show the adopted unit as current:\n%s", stdout)
	}
}

func TestAdopt_githubSettings(t *testing.T) {
	e := newEnv(t)
	dir := filepath.Join(e.root, "api")
	for p, c := range map[string]string{"modules/repository/main.tf": "resource {}\n", "versions.tf": "terraform {}\n", "main.tf": "module {}\n"} {
		writeFile(t, filepath.Join(dir, "infra", p), c)
	}
	writeFile(t, filepath.Join(dir, ".github", "workflows", "terraform.yml"), "name: Terraform\n")
	instanceRepo(t, dir, "")
	out, err := runAdopt(t, filepath.Join(dir, "infra"), "github", "settings")
	if err != nil || !strings.Contains(out, "adopted github/settings from api/. as version 1") {
		t.Fatalf("adopt = %q, %v", out, err)
	}
	stdout, _, err := runStatus(t, dir, "--root", e.root, "--github", "--verbose")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(stdout, "strands:\n  - github\nby_instance") || !strings.Contains(stdout, "unit: github/settings") || !strings.Contains(stdout, "state: current") {
		t.Errorf("status --github does not show the adopted unit as current:\n%s", stdout)
	}
}

func TestAdopt_severalUnits(t *testing.T) {
	e := newEnv(t)
	dir := filepath.Join(e.root, "api")
	writeFile(t, filepath.Join(dir, ".github", "workflows", "audit-go.yml"), "name: Audit\n")
	includeRepo(t, dir)
	if _, err := runAdopt(t, dir, "make", "go", "github/audit-go"); err == nil || !strings.Contains(err.Error(), "make go") || !strings.Contains(err.Error(), "make/go github/audit-go") {
		t.Errorf("mixed forms: error = %v, want both ways to name units", err)
	}
	if _, err := runAdopt(t, dir, "make/go", "skill/go"); err == nil || !strings.Contains(err.Error(), "skill") {
		t.Errorf("unknown strand: error = %v", err)
	}
	out, err := runAdopt(t, dir, "make/go", "github/audit-go")
	if err != nil {
		t.Fatal(err)
	}
	wantLines(t, out, "adopted make/go from api/. as version 1", "adopted github/audit-go from api/. as version 1")
	if n := strings.Count(out, "uncommitted: review"); n != 1 {
		t.Errorf("says %d times to commit:\n%s", n, out)
	}
	if h := e.hub(t); h.Units["make/go"].Latest() != 1 || h.Units["github/audit-go"].Latest() != 1 {
		t.Errorf("hub units = %+v", h.Units)
	}
}

// latestGo is the latest version of make/go in e's store.
func latestGo(t *testing.T, e updateEnv) int {
	t.Helper()
	h, err := store.Open(e.defaultStore(), gitx.NewRunner()).Hub()
	if err != nil {
		t.Fatal(err)
	}
	return h.Units["make/go"].Latest()
}

// newAdoptPullsEnv is newPullsEnv with a change to mk/go.mk on a's main that
// is not adopted yet. The store's latest version of make/go is 2.
func newAdoptPullsEnv(t *testing.T) updateEnv {
	t.Helper()
	e := newPullsEnv(t)
	yml := filepath.Join(e.inst, ".fripouille.yml")
	data, err := os.ReadFile(yml)
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, yml, strings.Replace(string(data), "version: 1", "version: 2", 1))
	writeFile(t, filepath.Join(e.inst, "mk", "go.mk"), "new:\n\techo adopted\n")
	gitT(t, e.inst, "commit", "-q", "-am", "change")
	gitT(t, e.inst, "push", "-q", "origin", "HEAD:main")
	return e
}

func TestAdoptPR(t *testing.T) {
	e, c, g := newAdoptPullsEnv(t), &confirmAnswers{answer: true}, &fakePulls{}
	out, err := runAdoptWith(t, e.inst, g, c, "make", "go", "--pr")
	if err != nil {
		t.Fatal(err)
	}
	if len(c.asked) != 1 || !strings.Contains(c.asked[0], "me/a") || !strings.Contains(c.asked[0], "merge") {
		t.Errorf("asked %q, want one question naming the repository", c.asked)
	}
	wantLines(t, out, "make/go: version 3", "+\techo adopted",
		"opened https://github.com/me/a/pull/7\n    ✅ merges when its checks pass\n", "git pull")
	if len(g.opened) != 1 || len(g.merged) != 1 || latestGo(t, e) != 3 {
		t.Errorf("opened %v, merged %v", g.opened, g.merged)
	}
	if s := gitT(t, e.inst, "status", "--porcelain"); s != "" {
		t.Errorf("the local copy changed: %q", s)
	}
}

func TestAdoptPR_noRequiredChecks(t *testing.T) {
	e, g := newAdoptPullsEnv(t), &fakePulls{unchecked: map[string]bool{"me/a": true}}
	out, err := runAdoptWith(t, e.inst, g, nil, "make/go", "--pr", "--yes")
	if err != nil {
		t.Fatal(err)
	}
	wantLines(t, out, "left open: main requires no checks, so it is for you to merge")
}

func TestAdoptPR_nothingSaved(t *testing.T) {
	for name, tt := range map[string]struct {
		g    *fakePulls
		c    *confirmAnswers
		args []string
		want string
		err  string
	}{
		"declined":   {g: &fakePulls{}, c: &confirmAnswers{}, want: "make/go: version 3"},
		"piped":      {g: &fakePulls{}, want: "plan only, nothing written"},
		"open":       {g: &fakePulls{open: []string{"https://github.com/me/a/pull/3"}}, args: []string{"--yes"}, err: "https://github.com/me/a/pull/3"},
		"signed out": {g: &fakePulls{signedOut: errors.New("run gh auth login")}, args: []string{"--yes"}, err: "gh auth login"},
	} {
		t.Run(name, func(t *testing.T) {
			e := newAdoptPullsEnv(t)
			out, err := runAdoptWith(t, e.inst, tt.g, tt.c, append(tt.args, "make", "go", "--pr")...)
			if (err == nil) != (tt.err == "") || (err != nil && !strings.Contains(err.Error(), tt.err)) {
				t.Errorf("error = %v, want %q", err, tt.err)
			}
			wantLines(t, out, tt.want)
			if latestGo(t, e) != 2 || strings.Contains(gitT(t, e.inst, "ls-remote", "origin"), "frip/") {
				t.Error("something was saved or pushed")
			}
		})
	}
}

func TestAdoptPR_nothingToAdopt(t *testing.T) {
	e, g := newAdoptPullsEnv(t), &fakePulls{}
	if _, err := runAdoptWith(t, e.inst, g, nil, "make/go", "--pr", "--yes"); err != nil {
		t.Fatal(err)
	}
	branch := "frip/adopt-2026-12-26-1"
	gitT(t, e.inst, "fetch", "-q", "origin", branch)
	gitT(t, e.inst, "push", "-q", "origin", "FETCH_HEAD:refs/heads/main")
	out, err := runAdoptWith(t, e.inst, g, &confirmAnswers{}, "make/go", "--pr")
	if err != nil {
		t.Fatal(err)
	}
	wantLines(t, out, "nothing to adopt")
	if len(g.opened) != 1 {
		t.Errorf("opened %v", g.opened)
	}
}

func TestAdoptPR_fails(t *testing.T) {
	e, g := newAdoptPullsEnv(t), &fakePulls{refusePull: map[string]bool{"me/a": true}}
	_, err := runAdoptWith(t, e.inst, g, nil, "make/go", "--pr", "--yes")
	if err == nil || !strings.Contains(err.Error(), "run this again") || !strings.Contains(err.Error(), "https://github.com/me/a/compare/main...frip/adopt-2026-12-26-1") {
		t.Errorf("error = %v", err)
	}
	if latestGo(t, e) != 3 {
		t.Error("the version was not kept")
	}
}
