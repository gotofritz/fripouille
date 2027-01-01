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
	"github.com/gotofritz/fripouille/internal/provision"
	"github.com/gotofritz/fripouille/internal/pulls"
	"github.com/gotofritz/fripouille/internal/store"
)

// provisionEnv is updateEnv, whose instance a lacks make/common, with
// github/settings in the store too.
type provisionEnv struct {
	updateEnv
	opened []string
	hcp    func() (provision.HCP, error)
	pulls  *fakePulls
	cwd    string // the instance when empty
}

func newProvisionEnv(t *testing.T, u updateEnv) *provisionEnv {
	t.Helper()
	addUnits(t, u)
	return &provisionEnv{updateEnv: u, hcp: func() (provision.HCP, error) {
		t.Error("asked for HCP Terraform")
		return nil, os.ErrInvalid
	}}
}

// addUnits puts units in the store that the instances of e lack.
func addUnits(t *testing.T, e updateEnv) {
	t.Helper()
	addVersion(t, e, 1, map[string]map[string][]byte{
		"make/common":       {"common.mk": []byte("help:\n\techo\n")},
		"github/pr-title":   {".github/workflows/pr-title.yml": []byte("name: PR title\n")},
		"tooling/gitignore": {".gitignore": []byte(".env\n")},
		"github/settings":   {"infra/modules/repository/main.tf": []byte("resource {}\n")},
	})
}

// addVersion puts version n of units in the store.
func addVersion(t *testing.T, e updateEnv, n int, units map[string]map[string][]byte) {
	t.Helper()
	s := store.Open(e.defaultStore(), gitx.NewRunner())
	h, err := s.Hub()
	if err != nil {
		t.Fatal(err)
	}
	files := map[string][]byte{}
	for key, content := range units {
		u := h.Units[key]
		if u.Versions == nil {
			u.Versions = map[int]hub.Version{}
		}
		u.Versions[n] = hub.Version{From: "x", Commit: "abc", Path: "x", Fingerprint: fingerprint.OfFiles(content)}
		h.Units[key] = u
		for p, c := range content {
			files[store.VersionPath(key, n)+"/"+p] = c
		}
	}
	if err := s.Commit(context.Background(), "more", h, files); err != nil {
		t.Fatal(err)
	}
}

// run runs frip provision in the instance; without answers there is no terminal.
func (e *provisionEnv) run(t *testing.T, answers string, args ...string) (stdout, stderr string, err error) {
	t.Helper()
	cmd := newProvisionCmd(provisionDeps{
		asker:    newTerminalProvisionAsker,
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

// hcpServer is an HCP Terraform with one organization and no workspace.
func hcpServer(t *testing.T) func() (provision.HCP, error) {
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
	return func() (provision.HCP, error) { return hcp.New(srv.URL, "login"), nil }
}

func TestProvision(t *testing.T) {
	e := newProvisionEnv(t, newUpdateEnv(t))
	gitT(t, e.inst, "remote", "add", "origin", "https://github.com/me/a.git")
	calls := fakeGH(t, map[string]string{
		"repos/me/a": `{"private":false,"has_issues":true,"default_branch":"main","description":"An app","permissions":{"admin":true}}`,
		"rulesets":   `[]`,
		"variables":  `{"variables":[]}`,
		"secrets":    `{"secrets":[]}`,
	})
	e.hcp = hcpServer(t)

	if _, _, err := e.run(t, "", "--yes"); err == nil || !strings.Contains(err.Error(), "terminal") {
		t.Errorf("--yes without a terminal: error = %v", err)
	}
	stdout, stderr, err := e.run(t, "y\n", "--workspace", "mine")
	if err != nil {
		t.Fatalf("%v\n%s", err, stderr)
	}
	wantLines(t, stdout, "me/a: this will\n", "  create the HCP Terraform workspace mine in my-org\n", "    adds a first infra/imports.tf and infra/main.tf, for you to change\n")
	wantLines(t, stderr, "only a.", "personal-access-tokens/new?", "made the branch frip/provision-2026-12-25-1")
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
	if b := e.branches(t); b != "frip/provision-2026-12-25-1" {
		t.Errorf("branches = %q", b)
	}
}

func TestTerminalPick(t *testing.T) {
	names := []string{"me", "work"}
	for in, want := range map[string]string{"2\n": "work", "me\n": "me", "9\nx\n1\n": "me"} {
		var out bytes.Buffer
		got, err := newTerminalProvisionAsker(strings.NewReader(in), &out).Pick("Which?", names)
		if got != want || err != nil {
			t.Errorf("Pick(%q) = %q, %v; want %q", in, got, err, want)
		}
		wantLines(t, out.String(), "Which?", "1) me", "2) work")
	}
	if _, err := newTerminalProvisionAsker(strings.NewReader(""), io.Discard).Pick("Which?", names); err == nil {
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

// ready answers for a repository that lacks only the files of the settings.
func (e *provisionEnv) ready(t *testing.T) {
	t.Helper()
	fakeGH(t, map[string]string{
		"repos/me/a": `{"private":false,"default_branch":"main","permissions":{"admin":true}}`,
		"rulesets":   `[]`,
		"variables":  `{"variables":[{"name":"TF_CLOUD_ORGANIZATION","value":"my-org"},{"name":"TF_WORKSPACE","value":"ws"}]}`,
		"secrets":    `{"secrets":[{"name":"TF_API_TOKEN"},{"name":"TF_GITHUB_TOKEN"}]}`,
	})
	e.hcp = func() (provision.HCP, error) { return localWorkspace{}, nil }
}

// localWorkspace is an HCP Terraform with every workspace in Local mode.
type localWorkspace struct{ provision.HCP }

func (localWorkspace) Organizations(context.Context) ([]string, error) {
	return []string{"my-org"}, nil
}

func (localWorkspace) Workspace(context.Context, string, string) (*hcp.Workspace, error) {
	return &hcp.Workspace{ID: "ws-1", Mode: hcp.ModeLocal}, nil
}

// @openspec provision#declined
// @openspec provision#no-terminal
// @openspec provision#in-the-root
func TestProvision_nothingChanged(t *testing.T) {
	e := newProvisionEnv(t, newUpdateEnv(t))
	e.ready(t)
	gitT(t, e.inst, "remote", "add", "origin", "https://github.com/me/a.git")
	for answers, want := range map[string]string{"": "plan only", "\n": "Go ahead? [y/N]"} {
		stdout, stderr, err := e.run(t, answers)
		if err != nil {
			t.Fatal(err)
		}
		wantLines(t, stdout, "me/a: this will\n  add github/settings version 1 on a new branch\n")
		wantLines(t, stderr, want)
		if b := e.branches(t); b != "" {
			t.Errorf("answer %q made %s", answers, b)
		}
	}
	e.cwd = e.updateEnv.cwd
	if _, _, err := e.run(t, ""); err == nil || !strings.Contains(err.Error(), "run frip provision in the repository") {
		t.Errorf("in the root: error = %v", err)
	}
}

// @openspec provision#pull-request
func TestProvisionPR(t *testing.T) {
	e := newProvisionEnv(t, newPullsEnv(t))
	e.pulls = &fakePulls{}
	e.ready(t)
	stdout, stderr, err := e.run(t, "y\n", "--pr")
	if err != nil {
		t.Fatal(err)
	}
	wantLines(t, stdout, "me/a: this will\n  add github/settings version 1 in a pull request\n")
	wantLines(t, stderr, "opened https://github.com/me/a/pull/7\n    left open: merging it applies the settings, so read its Terraform plan first")
	if len(e.pulls.opened) != 1 || len(e.pulls.merged) != 0 || e.branches(t) != "" {
		t.Errorf("opened %v, merged %v, local branches %q", e.pulls.opened, e.pulls.merged, e.branches(t))
	}
}
