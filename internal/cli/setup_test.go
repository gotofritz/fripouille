package cli

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/gotofritz/fripouille/internal/fingerprint"
	"github.com/gotofritz/fripouille/internal/gitx"
	"github.com/gotofritz/fripouille/internal/hcp"
	"github.com/gotofritz/fripouille/internal/hub"
	"github.com/gotofritz/fripouille/internal/pulls"
	"github.com/gotofritz/fripouille/internal/setup"
	"github.com/gotofritz/fripouille/internal/store"
)

// setupEnv is updateEnv, whose instance a lacks make/common, with
// github/settings in the store too.
type setupEnv struct {
	updateEnv
	opened []string
	hcp    func() (setup.HCP, error)
	pulls  *fakePulls
	cwd    string // the instance when empty
}

func newSetupEnv(t *testing.T) *setupEnv {
	t.Helper()
	return addSetupUnits(t, newUpdateEnv(t))
}

// newSetupPullsEnv is newSetupEnv with a second instance, b, like a, both on
// GitHub, run in the root.
func newSetupPullsEnv(t *testing.T) *setupEnv {
	t.Helper()
	e := addSetupUnits(t, newPullsEnv(t))
	e.pulls, e.cwd = &fakePulls{}, e.updateEnv.cwd
	return e
}

func addSetupUnits(t *testing.T, u updateEnv) *setupEnv {
	t.Helper()
	e := &setupEnv{updateEnv: u, hcp: func() (setup.HCP, error) {
		t.Error("asked for HCP Terraform")
		return nil, os.ErrInvalid
	}}
	s := store.Open(e.defaultStore(), gitx.NewRunner())
	h, err := s.Hub()
	if err != nil {
		t.Fatal(err)
	}
	files := map[string][]byte{}
	for key, content := range map[string]map[string][]byte{
		"make/common":       {"common.mk": []byte("help:\n\techo\n")},
		"github/pr-title":   {".github/workflows/pr-title.yml": []byte("name: PR title\n")},
		"tooling/gitignore": {".gitignore": []byte(".env\n")},
		"github/settings":   {"infra/modules/repository/main.tf": []byte("resource {}\n")},
	} {
		h.Units[key] = hub.Unit{Versions: map[int]hub.Version{1: {From: "x", Commit: "abc", Path: "x", Fingerprint: fingerprint.OfFiles(content)}}}
		for p, c := range content {
			files[store.VersionPath(key, 1)+"/"+p] = c
		}
	}
	if err := s.Commit(context.Background(), "more", h, files); err != nil {
		t.Fatal(err)
	}
	return e
}

// run runs frip setup in the instance; without answers there is no terminal.
func (e *setupEnv) run(t *testing.T, answers string, args ...string) (stdout, stderr string, err error) {
	t.Helper()
	cmd := newSetupCmd(setupDeps{
		asker:    newTerminalSetupAsker,
		terminal: func(io.Reader, io.Writer) bool { return answers != "" },
		getwd: func() (string, error) {
			if e.cwd != "" {
				return e.cwd, nil
			}
			return e.inst, nil
		},
		now:    func() time.Time { return time.Date(2026, 12, 25, 9, 0, 0, 0, time.UTC) },
		hcp:    e.hcp,
		github: func() pulls.GitHub { return e.pulls },
		sleep:  sleep,
		open:   func(_ context.Context, url string) { e.opened = append(e.opened, url) },
	})
	var out, errOut bytes.Buffer
	cmd.SetIn(strings.NewReader(answers))
	cmd.SetOut(&out)
	cmd.SetErr(&errOut)
	cmd.SetArgs(args)
	err = cmd.Execute()
	return out.String(), errOut.String(), err
}

func TestSetup_make(t *testing.T) {
	e := newSetupEnv(t)
	calls := fakeGH(t, map[string]string{})
	for _, answers := range []string{"", "\n", "n\n"} {
		stdout, stderr, err := e.run(t, answers, "make")
		if err != nil {
			t.Fatal(err)
		}
		wantLines(t, stdout, "a: this will\n  add make/common version 1 on the new branch frip/setup-make\n", "include mk/common.mk")
		if answers == "" {
			wantLines(t, stderr, "--yes")
		} else {
			wantLines(t, stderr, "Go ahead? [y/N]")
		}
		if b := e.branches(t); b != "" {
			t.Errorf("answer %q made %s", answers, b)
		}
	}
	if _, stderr, err := e.run(t, "y\n", "make"); err != nil || !strings.Contains(stderr, "created branch frip/setup-make") {
		t.Errorf("stderr = %s, error = %v", stderr, err)
	}
	if b := e.branches(t); b != "frip/setup-make" {
		t.Errorf("branches = %q", b)
	}
	stdout, stderr, err := e.run(t, "y\n", "make")
	if err != nil || strings.Contains(stderr, "Go ahead") {
		t.Errorf("again: stderr = %s, error = %v", stderr, err)
	}
	wantLines(t, stdout, "a: nothing to add", "merge it")
	if _, err := os.Stat(calls); err == nil {
		t.Error("frip setup make ran gh")
	}
	gitT(t, e.inst, "branch", "-D", "frip/setup-make")
	if _, _, err := e.run(t, "", "make", "--yes"); err != nil || e.branches(t) != "frip/setup-make" {
		t.Errorf("--yes: branches %q, error %v", e.branches(t), err)
	}
}

func TestSetup_misuse(t *testing.T) {
	e := newSetupEnv(t)
	for want, args := range map[string][]string{
		`unknown strand "docker"`:                 {"docker"},
		"--org is for":                            {"make", "--org", "x"},
		"--renew is for":                          {"make", "--renew"},
		"--workspace is for":                      {"make", "--workspace", "x"},
		"--org is for frip setup github":          {"--org", "x"},
		"--component is for one strand":           {"--component", "ui"},
		"ci is not a unit":                        {"github", "ci"},
		"--org is for frip setup github settings": {"github", "pr-title", "--org", "x"},
	} {
		if _, _, err := e.run(t, "", args...); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("setup %v: error = %v, want %q", args, err, want)
		}
	}
}

func TestSetup_everyStrand(t *testing.T) {
	e := newSetupEnv(t)
	calls := fakeGH(t, map[string]string{})
	stdout, stderr, err := e.run(t, "y\n")
	if err != nil || !strings.Contains(stderr, "created branch frip/setup:") {
		t.Errorf("stderr = %s, error = %v", stderr, err)
	}
	wantLines(t, stdout, "a: this will\n", "make/common", "github/pr-title", "tooling/gitignore", "run frip setup github for it")
	if strings.Count(stderr, "Go ahead") != 1 {
		t.Errorf("asked more or less than once: %s", stderr)
	}
	if _, err := os.Stat(calls); err == nil {
		t.Error("frip setup ran gh")
	}
}

func TestSetup_everyStrandPulls(t *testing.T) {
	e := newSetupPullsEnv(t)
	_, stderr, err := e.run(t, "", "--pr", "--yes")
	if err != nil {
		t.Fatalf("%v\n%s", err, stderr)
	}
	if len(e.pulls.opened) != 2 {
		t.Errorf("made %v, want one for each repository", e.pulls.opened)
	}
}

func TestSetup_oneUnit(t *testing.T) {
	e := newSetupEnv(t)
	calls := fakeGH(t, map[string]string{})
	if _, stderr, err := e.run(t, "", "github", "pr-title", "--yes"); err != nil || !strings.Contains(stderr, "created branch frip/setup-github") {
		t.Errorf("stderr = %s, error = %v", stderr, err)
	}
	if _, err := os.Stat(calls); err == nil {
		t.Error("frip setup github pr-title ran gh")
	}
	if got := gitT(t, e.inst, "show", "frip/setup-github:.github/workflows/pr-title.yml"); strings.TrimSpace(got) != "name: PR title" {
		t.Errorf("workflow = %q", got)
	}
}

// hcpServer is an HCP Terraform with one organization and no workspace.
func hcpServer(t *testing.T) func() (setup.HCP, error) {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method + " " + r.URL.Path {
		case "GET /api/v2/organizations":
			io.WriteString(w, `{"data":[{"attributes":{"name":"my-org"}}]}`) //nolint:errcheck // the test sees it
		case "GET /api/v2/account/details":
			io.WriteString(w, `{"data":{"id":"user-1"}}`) //nolint:errcheck // as above
		case "POST /api/v2/users/user-1/authentication-tokens":
			io.WriteString(w, `{"data":{"id":"at-1","attributes":{"token":"hcp-s3cret"}}}`) //nolint:errcheck // as above
		case "POST /api/v2/organizations/my-org/workspaces":
			io.WriteString(w, `{}`) //nolint:errcheck // as above
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(srv.Close)
	return func() (setup.HCP, error) { return hcp.New(srv.URL, "login"), nil }
}

func TestSetup_github(t *testing.T) {
	e := newSetupEnv(t)
	gitT(t, e.inst, "remote", "add", "origin", "https://github.com/me/a.git")
	calls := fakeGH(t, map[string]string{
		"repos/me/a": `{"private":false,"has_issues":true,"default_branch":"main","description":"An app","permissions":{"admin":true}}`,
		"rulesets":   `[]`,
		"variables":  `{"variables":[]}`,
		"secrets":    `{"secrets":[]}`,
	})
	e.hcp = hcpServer(t)

	if _, _, err := e.run(t, "", "github", "--yes"); err == nil || !strings.Contains(err.Error(), "terminal") {
		t.Errorf("--yes without a terminal: error = %v", err)
	}
	stdout, stderr, err := e.run(t, "y\n", "github", "--workspace", "mine")
	if err != nil {
		t.Fatalf("%v\n%s", err, stderr)
	}
	wantLines(t, stdout, "me/a: this will\n", "  create the HCP Terraform workspace mine in my-org\n", "    with a first infra/imports.tf and infra/main.tf\n")
	wantLines(t, stderr, "only a.", "personal-access-tokens/new?", "created branch frip/setup-github")
	if len(e.opened) != 1 {
		t.Errorf("opened %v", e.opened)
	}
	data, err := os.ReadFile(calls)
	if err != nil {
		t.Fatal(err)
	}
	wantLines(t, string(data), "variable set TF_WORKSPACE --repo github.com/me/a --body=mine", "secret set TF_API_TOKEN --repo github.com/me/a", "secret set TF_GITHUB_TOKEN --repo github.com/me/a")
	if strings.Contains(string(data)+stdout+stderr, "s3cret") {
		t.Error("the token is shown")
	}
	if b := e.branches(t); b != "frip/setup-github" {
		t.Errorf("branches = %q", b)
	}
}

func TestTerminalPick(t *testing.T) {
	names := []string{"me", "work"}
	for in, want := range map[string]string{"2\n": "work", "me\n": "me", "9\nx\n1\n": "me"} {
		var out bytes.Buffer
		got, err := newTerminalSetupAsker(strings.NewReader(in), &out).Pick("Which?", names)
		if got != want || err != nil {
			t.Errorf("Pick(%q) = %q, %v; want %q", in, got, err, want)
		}
		wantLines(t, out.String(), "Which?", "1) me", "2) work")
	}
	if _, err := newTerminalSetupAsker(strings.NewReader(""), io.Discard).Pick("Which?", names); err == nil {
		t.Error("no error at the end of input")
	}
}

func TestBrowserCommand(t *testing.T) {
	for goos, want := range map[string][]string{
		"darwin":  {"open", "u"},
		"linux":   {"xdg-open", "u"},
		"windows": {"rundll32", "url.dll,FileProtocolHandler", "u"},
	} {
		if got := browserCommand(goos, "u"); !reflect.DeepEqual(got, want) {
			t.Errorf("browserCommand(%s) = %v, want %v", goos, got, want)
		}
	}
}

func TestLoginToHCP(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("APPDATA", filepath.Join(home, "none"))
	t.Setenv("TF_TOKEN_app_terraform_io", "")
	if _, err := loginToHCP(); err == nil {
		t.Error("no error without a login")
	}
	t.Setenv("TF_TOKEN_app_terraform_io", "x")
	if c, err := loginToHCP(); err != nil || c == nil {
		t.Errorf("loginToHCP() = %v, %v", c, err)
	}
}
