package setup_test

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/gotofritz/fripouille/internal/ghx"
	"github.com/gotofritz/fripouille/internal/hcp"
	"github.com/gotofritz/fripouille/internal/setup"
)

// fakeGitHub is a repository on GitHub. Values given to the writer end up in
// variables and secrets; fail names the ones it refuses.
type fakeGitHub struct {
	repo      ghx.Repository
	err       error
	rulesets  []ghx.Ruleset
	variables map[string]string
	secrets   map[string]string
	fail      string
	log       *[]string

	// For pull requests, by "owner/name".
	signedOut        error
	open             map[string]string
	pulls            map[string]ghx.PullRequest
	private, noToken string // repositories that are
}

func (g *fakeGitHub) Repository(_ context.Context, repo string) (ghx.Repository, error) {
	r := g.repo
	r.FullName = repo
	r.Public = r.Public && repo != g.private
	return r, g.err
}

func (g *fakeGitHub) BranchRulesets(context.Context, string) ([]ghx.Ruleset, error) {
	return g.rulesets, nil
}

func (g *fakeGitHub) VariableValues(context.Context, string) (map[string]string, error) {
	return g.variables, nil
}

func (g *fakeGitHub) Variables(context.Context, string) ([]string, error) { return nil, nil }

func (g *fakeGitHub) LastPushRun(context.Context, string, string) (*ghx.Run, error) { return nil, nil }

func (g *fakeGitHub) Secrets(_ context.Context, repo string) ([]string, error) {
	var out []string
	for n := range g.secrets {
		if repo != g.noToken || n != "TF_GITHUB_TOKEN" {
			out = append(out, n)
		}
	}
	return out, nil
}

func (g *fakeGitHub) set(into map[string]string, repo, name, value string) error {
	if name == g.fail {
		return errors.New("GitHub refused")
	}
	into[name] = value
	*g.log = append(*g.log, repo+" "+name)
	return nil
}

func (g *fakeGitHub) SetVariable(_ context.Context, repo, name, value string) error {
	return g.set(g.variables, repo, name, value)
}

func (g *fakeGitHub) SetSecret(_ context.Context, repo, name, value string) error {
	return g.set(g.secrets, repo, name, value)
}

func (g *fakeGitHub) AskSecret(_ context.Context, repo, name string) error {
	return g.set(g.secrets, repo, name, "typed")
}

// fakeHCP is an HCP Terraform with organizations and workspaces ("org/name").
type fakeHCP struct {
	orgs       []string
	workspaces map[string]*hcp.Workspace
	tokens     map[string]string // id -> description and expiry
	log        *[]string
}

func (h *fakeHCP) Organizations(context.Context) ([]string, error) { return h.orgs, nil }

func (h *fakeHCP) Workspace(_ context.Context, org, name string) (*hcp.Workspace, error) {
	return h.workspaces[org+"/"+name], nil
}

func (h *fakeHCP) CreateWorkspace(_ context.Context, org, name string) error {
	h.workspaces[org+"/"+name] = &hcp.Workspace{ID: "ws-new", Mode: hcp.ModeLocal}
	*h.log = append(*h.log, "workspace "+org+"/"+name)
	return nil
}

func (h *fakeHCP) UseLocalMode(_ context.Context, id string) error {
	for _, w := range h.workspaces {
		if w.ID == id {
			w.Mode = hcp.ModeLocal
		}
	}
	return nil
}

const hcpToken = "hcp-s3cret"

func (h *fakeHCP) CreateToken(_ context.Context, description string, expires time.Time) (string, string, error) {
	id := fmt.Sprintf("at-%d", len(h.tokens)+1)
	h.tokens[id] = description + " " + expires.Format(time.DateOnly)
	return id, hcpToken, nil
}

func (h *fakeHCP) DeleteToken(_ context.Context, id string) error {
	delete(h.tokens, id)
	return nil
}

// world is everything frip setup github works with.
type world struct {
	*env
	gh     *fakeGitHub
	hcp    *fakeHCP
	log    []string
	opened []string
}

func newWorld(t *testing.T) *world {
	t.Helper()
	w := &world{env: newEnv(t)}
	w.gh = &fakeGitHub{
		repo:      ghx.Repository{Public: true, Admin: true, Description: "Katas", HasIssues: true, DefaultBranch: "main"},
		variables: map[string]string{}, secrets: map[string]string{}, log: &w.log,
	}
	w.hcp = &fakeHCP{orgs: []string{"me-org"}, workspaces: map[string]*hcp.Workspace{}, tokens: map[string]string{}, log: &w.log}
	w.version(t, "github/settings", 1, map[string]string{module: "resource {}\n", "infra/versions.tf": "terraform {}\n", workflow: "name: Terraform\n"})
	return w
}

func (w *world) repo(t *testing.T, name string, files map[string]string) string {
	t.Helper()
	dir := w.env.repo(t, name, files)
	git(t, dir, "remote", "add", "origin", "git@github.com:me/"+name+".git")
	return dir
}

func (w *world) options(t *testing.T, cwd string) setup.Options {
	t.Helper()
	opts := w.env.options(t, "github", cwd)
	opts.Outside = setup.Outside{
		GitHub: w.gh, Writer: w.gh, HCP: func() (setup.HCP, error) { return w.hcp, nil },
		Open: func(url string) { w.opened = append(w.opened, url) },
		Now:  func() time.Time { return time.Date(2026, 12, 25, 22, 0, 0, 0, time.UTC) },
	}
	return opts
}

func (w *world) ready() {
	w.gh.variables = map[string]string{"TF_CLOUD_ORGANIZATION": "me-org", "TF_WORKSPACE": "ws"}
	w.gh.secrets = map[string]string{"TF_API_TOKEN": "old", "TF_GITHUB_TOKEN": "old"}
	w.hcp.workspaces["me-org/ws"] = &hcp.Workspace{ID: "ws-1", Mode: hcp.ModeLocal, Resources: 5}
}

func TestGitHub_nothingThere(t *testing.T) {
	w := newWorld(t)
	w.gh.rulesets = []ghx.Ruleset{{ID: 9, Name: "protect-main", Include: []string{"~DEFAULT_BRANCH"}, Checks: []string{"qa"}}}
	dir := w.repo(t, "miyagi", map[string]string{"infra/versions.tf": "old\n", workflow: "name: Terraform\n"})
	p := plan(t, w.options(t, dir))
	if p.Subject != "me/miyagi" || !p.Asks {
		t.Errorf("plan = %+v", p)
	}
	var steps []string
	for _, s := range p.Steps {
		steps = append(steps, s.Text)
	}
	if want := []string{
		"create the HCP Terraform workspace miyagi-workspace in me-org",
		"set the variables TF_CLOUD_ORGANIZATION and TF_WORKSPACE",
		"create an HCP Terraform token and save it as the secret TF_API_TOKEN",
		"ask you for a GitHub token and save it as the secret TF_GITHUB_TOKEN",
		"add github/settings version 1 on the new branch frip/setup-github",
	}; !reflect.DeepEqual(steps, want) {
		t.Errorf("steps =\n%s\nwant\n%s", strings.Join(steps, "\n"), strings.Join(want, "\n"))
	}
	wants(t, describe(p), "with a first infra/imports.tf and infra/main.tf", "replacing infra/versions.tf")
	if len(w.log) != 0 || len(w.hcp.tokens) != 0 {
		t.Errorf("planning changed something: %v", w.log)
	}

	said := apply(t, p)
	if want := []string{"workspace me-org/miyagi-workspace", "me/miyagi TF_CLOUD_ORGANIZATION", "me/miyagi TF_WORKSPACE", "me/miyagi TF_API_TOKEN", "me/miyagi TF_GITHUB_TOKEN"}; !reflect.DeepEqual(w.log, want) {
		t.Errorf("did %v, want %v", w.log, want)
	}
	if w.gh.variables["TF_CLOUD_ORGANIZATION"] != "me-org" || w.gh.variables["TF_WORKSPACE"] != "miyagi-workspace" || w.gh.secrets["TF_API_TOKEN"] != hcpToken {
		t.Errorf("saved %v and %v", w.gh.variables, w.gh.secrets)
	}
	if want := map[string]string{"at-1": "frip: me/miyagi 2027-12-20"}; !reflect.DeepEqual(w.hcp.tokens, want) {
		t.Errorf("tokens = %v, want %v", w.hcp.tokens, want)
	}
	if len(w.opened) != 1 {
		t.Fatalf("opened %v", w.opened)
	}
	wants(t, w.opened[0], "https://github.com/settings/personal-access-tokens/new?", "administration=write", "target_name=me", "expires_in=360", "name=")
	wants(t, said, w.opened[0], "only miyagi", "2027-12-20", "frip/setup-github")
	if strings.Contains(said+describe(p), hcpToken) {
		t.Error("the token is shown")
	}
	wants(t, git(t, dir, "show", "frip/setup-github:infra/main.tf"), `"Katas"`, `"qa"`)
	wants(t, git(t, dir, "show", "frip/setup-github:infra/imports.tf"), "miyagi:9")
	if got := git(t, dir, "show", "frip/setup-github:infra/versions.tf"); got != "terraform {}\n" {
		t.Errorf("versions.tf = %s", got)
	}
	git(t, dir, "merge", "-q", "--ff-only", "frip/setup-github")
	if p := plan(t, w.options(t, dir)); len(p.Steps)+len(p.Leave) != 0 || p.Asks {
		t.Errorf("after the merge: %s", describe(p))
	}
	w.wantCurrent(t, "miyagi", "github", "settings")
}

func TestGitHub_olderTerraform(t *testing.T) {
	w := newWorld(t)
	w.ready()
	dir := w.repo(t, "luthor", map[string]string{"infra/repository.tf": "resource \"github_repository\" \"this\" {\n}\n"})
	p := plan(t, w.options(t, dir))
	wants(t, describe(p), "infra/repository.tf", `module "luthor"`, "import {")
	apply(t, p)
	if got := files(t, dir, "frip/setup-github"); slices.Contains(got, "infra/main.tf") || !slices.Contains(got, module) {
		t.Errorf("branch has %v", got)
	}
}

func TestGitHub_onlyWhatIsMissing(t *testing.T) {
	w := newWorld(t)
	w.ready()
	delete(w.gh.secrets, "TF_GITHUB_TOKEN")
	dir := w.repo(t, "api", map[string]string{
		".fripouille.yml": "components: {}\nsynced:\n  .:\n    github/settings: { version: 1, path: " + module + " }\n",
		module:            "resource {}\n", "infra/main.tf": "module \"api\" {}\n",
	})
	p := plan(t, w.options(t, dir))
	if len(p.Steps) != 1 || !strings.Contains(p.Steps[0].Text, "TF_GITHUB_TOKEN") || len(p.Leave) != 0 {
		t.Errorf("plan = %s", describe(p))
	}

	w.ready()
	opts := w.options(t, dir)
	if p := plan(t, opts); len(p.Steps) != 0 {
		t.Errorf("with all there: %s", describe(p))
	}
	opts.Outside.Renew = true
	p = plan(t, opts)
	if len(p.Steps) != 2 {
		t.Errorf("renewing: %s", describe(p))
	}
	said := apply(t, p)
	if w.gh.secrets["TF_API_TOKEN"] != hcpToken || w.gh.secrets["TF_GITHUB_TOKEN"] != "typed" || len(w.log) != 2 {
		t.Errorf("secrets = %v, did %v", w.gh.secrets, w.log)
	}
	wants(t, said, "https://app.terraform.io/app/settings/tokens", "https://github.com/settings/personal-access-tokens")
}

func TestGitHub_names(t *testing.T) {
	remote := func(resources int) *hcp.Workspace {
		return &hcp.Workspace{ID: "ws-9", Mode: "remote", Resources: resources}
	}
	for _, tc := range []struct {
		name    string
		repo    string
		change  func(*world, *setup.Outside)
		want    string
		wantErr string
	}{
		{"dots", "me.github.io", nil, "workspace me-github-io-workspace in me-org", ""},
		{"flags", "api", func(w *world, o *setup.Outside) { w.hcp.orgs, o.Org, o.Workspace = []string{"a", "b"}, "b", "x" }, "workspace x in b", ""},
		{"picked", "api", func(w *world, o *setup.Outside) {
			w.hcp.orgs = []string{"a", "b"}
			o.Pick = func(_ string, names []string) (string, error) { return names[1], nil }
		}, "in b", ""},
		{"no one to pick", "api", func(w *world, _ *setup.Outside) { w.hcp.orgs = []string{"a", "b"} }, "", "--org"},
		{"no organization", "api", func(w *world, _ *setup.Outside) { w.hcp.orgs = nil }, "", "no organization"},
		{"organization of someone else", "api", func(_ *world, o *setup.Outside) { o.Org = "them" }, "", "them"},
		{"org against the variable", "api", func(w *world, o *setup.Outside) { w.ready(); o.Org = "other" }, "", "TF_CLOUD_ORGANIZATION is me-org"},
		{"workspace against the variable", "api", func(w *world, o *setup.Outside) { w.ready(); o.Workspace = "other" }, "", "TF_WORKSPACE is ws"},
		{"another repository's", "api", func(w *world, o *setup.Outside) {
			o.Workspace = "griot-workspace"
			w.hcp.workspaces["me-org/griot-workspace"] = remote(4)
		}, "", "griot-workspace"},
		{"an empty one", "api", func(w *world, _ *setup.Outside) { w.hcp.workspaces["me-org/api-workspace"] = remote(0) }, "change the HCP Terraform workspace api-workspace in me-org from remote to Local mode", ""},
		{"its own, in remote mode", "api", func(w *world, _ *setup.Outside) { w.ready(); w.hcp.workspaces["me-org/ws"] = remote(4) }, "workspace ws in me-org from remote to Local mode", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorld(t)
			opts := w.options(t, w.repo(t, tc.repo, nil))
			if tc.change != nil {
				tc.change(w, &opts.Outside)
			}
			p, err := setup.Make(context.Background(), opts)
			if tc.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
					t.Errorf("error = %v, want %q", err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			wants(t, describe(p), tc.want)
			apply(t, p)
			for name, ws := range w.hcp.workspaces {
				if ws.Mode != hcp.ModeLocal {
					t.Errorf("%s is in %s mode", name, ws.Mode)
				}
			}
		})
	}
}

func TestGitHub_refusals(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change func(*testing.T, *world, string, *setup.Options)
		want   string
	}{
		{"private", func(_ *testing.T, w *world, _ string, _ *setup.Options) { w.gh.repo.Public = false }, "public repository: on GitHub's free plan a private one has no rulesets. To do without them, put github/settings under not_needed"},
		{"not an admin", func(_ *testing.T, w *world, _ string, _ *setup.Options) { w.gh.repo.Admin = false }, "admin"},
		{"signed out", func(_ *testing.T, w *world, _ string, _ *setup.Options) { w.gh.err = errors.New("gh is not signed in") }, "gh is not signed in"},
		{"no HCP login", func(_ *testing.T, _ *world, _ string, o *setup.Options) {
			o.Outside.HCP = func() (setup.HCP, error) { return nil, errors.New("run terraform login") }
		}, "run terraform login"},
		{"no origin", func(t *testing.T, _ *world, dir string, _ *setup.Options) { git(t, dir, "remote", "remove", "origin") }, "origin"},
		{"a component", func(_ *testing.T, _ *world, _ string, o *setup.Options) { o.Component = "ui" }, "whole repository"},
		{"not needed", func(t *testing.T, _ *world, dir string, _ *setup.Options) {
			put(t, dir, ".fripouille.yml", "components: {}\nnot_needed:\n  .: [github/settings]\n")
			git(t, dir, "commit", "-q", "-am", "no")
		}, "not_needed"},
		{"named, and not needed", func(t *testing.T, _ *world, dir string, o *setup.Options) {
			put(t, dir, ".fripouille.yml", "components: {}\nnot_needed:\n  .: [github/settings]\n")
			git(t, dir, "commit", "-q", "-am", "no")
			o.Unit = "settings"
		}, "github/settings is under not_needed"},
		{"not a unit", func(_ *testing.T, _ *world, _ string, o *setup.Options) { o.Unit = "ci" }, "ci is not a unit"},
		{"not in the store", func(_ *testing.T, _ *world, _ string, o *setup.Options) { o.Unit = "pr-title" }, "frip adopt github pr-title"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorld(t)
			dir := w.repo(t, "api", nil)
			opts := w.options(t, dir)
			tc.change(t, w, dir, &opts)
			if _, err := setup.Make(context.Background(), opts); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("error = %v, want %q", err, tc.want)
			}
			if len(w.log) != 0 {
				t.Errorf("did %v", w.log)
			}
		})
	}
	t.Run("nothing in the store", func(t *testing.T) {
		w := newWorld(t)
		dir := w.repo(t, "api", nil)
		opts := w.options(t, dir)
		opts.Store = newEnv(t).store
		if _, err := setup.Make(context.Background(), opts); err == nil || !strings.Contains(err.Error(), "frip adopt github settings") {
			t.Errorf("error = %v", err)
		}
	})
}

func TestGitHub_interrupted(t *testing.T) {
	w := newWorld(t)
	dir := w.repo(t, "api", nil)
	w.gh.fail = "TF_API_TOKEN"
	_, err := setup.Apply(context.Background(), plan(t, w.options(t, dir)), func(string) {})
	if err == nil || strings.Contains(err.Error(), hcpToken) {
		t.Fatalf("error = %v", err)
	}
	wants(t, err.Error(), "TF_API_TOKEN: GitHub refused", "create the HCP Terraform workspace", "again")
	if len(w.hcp.tokens) != 0 {
		t.Errorf("tokens left: %v", w.hcp.tokens)
	}
	if len(w.opened) != 0 {
		t.Error("went on to the GitHub token")
	}

	w.gh.fail = "TF_GITHUB_TOKEN"
	if _, err := setup.Apply(context.Background(), plan(t, w.options(t, dir)), func(string) {}); err == nil {
		t.Fatal("no error")
	}
	w.gh.fail = ""
	p := plan(t, w.options(t, dir))
	if len(p.Steps) != 2 || !strings.Contains(p.Steps[0].Text, "TF_GITHUB_TOKEN") || !strings.Contains(p.Steps[1].Text, "frip/setup-github") {
		t.Errorf("the rest = %s", describe(p))
	}
	apply(t, p)
}

const titleFile = ".github/workflows/pr-title.yml"

func (w *world) titleCheck(t *testing.T) {
	t.Helper()
	w.version(t, "github/pr-title", 1, map[string]string{titleFile: "shared\n"})
}

// offline makes any request a failure.
func offline(t *testing.T, w *world, opts *setup.Options) {
	t.Helper()
	w.gh.err = errors.New("asked GitHub")
	opts.Outside.HCP = func() (setup.HCP, error) { return nil, errors.New("asked HCP Terraform") }
}

func TestGitHub_oneUnit(t *testing.T) {
	w := newWorld(t)
	w.titleCheck(t)
	dir := w.repo(t, "api", nil)
	git(t, dir, "remote", "remove", "origin")
	opts := w.options(t, dir)
	opts.Unit = "pr-title"
	offline(t, w, &opts)
	p := plan(t, opts)
	if len(p.Steps) != 1 || len(p.Leave)+len(p.Notes) != 0 || p.Subject != "api" {
		t.Fatalf("plan of %s = %s", p.Subject, describe(p))
	}
	apply(t, p)
	if got, want := files(t, dir, "frip/setup-github"), []string{".fripouille.yml", titleFile}; !reflect.DeepEqual(got, want) {
		t.Errorf("branch has %v, want %v", got, want)
	}
	git(t, dir, "merge", "-q", "--ff-only", "frip/setup-github")
	w.gh.err = nil
	w.wantCurrent(t, "api", "github", "pr-title")

	opts.Outside.Renew = true
	if _, err := setup.Make(context.Background(), opts); err == nil || !strings.Contains(err.Error(), "--renew") {
		t.Errorf("renewing without the settings: error = %v", err)
	}
}

func TestGitHub_settingsNotNeeded(t *testing.T) {
	w := newWorld(t)
	w.titleCheck(t)
	dir := w.repo(t, "blog", map[string]string{".fripouille.yml": "components: {}\nnot_needed:\n  .: [github/settings]\n"})
	opts := w.options(t, dir)
	offline(t, w, &opts)
	p := plan(t, opts)
	if len(p.Steps) != 1 || !strings.Contains(p.Steps[0].Text, "add github/pr-title version 1 on") {
		t.Errorf("plan = %s", describe(p))
	}
	wants(t, describe(p), "github/settings is declared as not needed: left out")
	apply(t, p)
	if got := files(t, dir, "frip/setup-github"); !reflect.DeepEqual(got, []string{".fripouille.yml", titleFile}) {
		t.Errorf("branch has %v", got)
	}
}

func TestGitHub_unitNotInTheStore(t *testing.T) {
	w := newWorld(t)
	w.ready()
	p := plan(t, w.options(t, w.repo(t, "api", nil)))
	wants(t, describe(p), "add github/settings version 1", "the store has no github/pr-title", "frip adopt github pr-title")
}

func TestGitHub_unitsOfALanguage(t *testing.T) {
	w := newWorld(t)
	w.titleCheck(t)
	w.version(t, "github/audit-python", 1, map[string]string{".github/workflows/audit-python.yml": "py\n"})
	w.version(t, "github/audit-go", 1, map[string]string{".github/workflows/audit-go.yml": "go\n"})
	yml := "components: {}\nnot_needed:\n  .: [github/settings]\n"
	dir := w.repo(t, "shop", map[string]string{".fripouille.yml": yml, "server/pyproject.toml": ""})
	opts := w.options(t, dir)
	offline(t, w, &opts)

	p := plan(t, opts)
	wants(t, describe(p), "github/audit-python version 1", "github/pr-title version 1")
	if text := describe(p); strings.Contains(text, "-go") {
		t.Errorf("a Go unit is mentioned: %s", text)
	}
	opts.Unit = "audit-go"
	if p := plan(t, opts); len(p.Steps)+len(p.Notes)+len(p.Leave) != 0 {
		t.Errorf("audit-go: plan = %s, want nothing", describe(p))
	}
}

func TestGitHub_notRecorded(t *testing.T) {
	for name, tt := range map[string]struct {
		content, yml string
		want         string // of the step; "" for none
		replaced     bool
	}{
		"its own":    {"mine\n", "", "add github/pr-title version 1 on", true},
		"the same":   {"shared\n", "", "add github/pr-title version 1 on", false},
		"not needed": {"mine\n", "not_needed:\n  .: [github/pr-title]\n", "", false},
		"recorded":   {"mine\n", "synced:\n  .:\n    github/pr-title: { version: 1, path: " + titleFile + " }\n", "", false},
	} {
		t.Run(name, func(t *testing.T) {
			w := newWorld(t)
			w.ready()
			w.titleCheck(t)
			dir := w.repo(t, "griot", map[string]string{
				titleFile: tt.content, module: "resource {}\n", "infra/main.tf": "module \"griot\" {}\n",
				".fripouille.yml": "components: {}\n" + tt.yml,
			})
			opts := w.options(t, dir)
			if tt.yml == "" || name == "recorded" {
				opts.Unit = "pr-title"
			} else { // the settings alone are left to set up
				git(t, dir, "rm", "-q", "-r", "infra")
				git(t, dir, "commit", "-q", "-m", "x")
			}
			p := plan(t, opts)
			text := describe(p)
			if name == "not needed" {
				if strings.Contains(text, "replacing") || strings.Contains(text, "add github/pr-title") {
					t.Errorf("plan = %s", text)
				}
				wants(t, text, "github/pr-title is declared as not needed", "add github/settings")
				return
			}
			if tt.want == "" {
				if len(p.Steps) != 0 {
					t.Errorf("plan = %s", text)
				}
				return
			}
			wants(t, text, tt.want)
			if got := strings.Contains(text, "replacing "+titleFile); got != tt.replaced {
				t.Errorf("replaced = %v, want %v: %s", got, tt.replaced, text)
			}
			apply(t, p)
			changed := ".fripouille.yml\n"
			if tt.replaced {
				changed += titleFile + "\n"
			}
			if got := git(t, dir, "diff", "--name-only", "HEAD", "frip/setup-github"); got != changed {
				t.Errorf("changed %q, want %q", got, changed)
			}
			if got := git(t, dir, "show", "frip/setup-github:"+titleFile); got != "shared\n" {
				t.Errorf("workflow = %q", got)
			}
		})
	}
}

// A repository whose settings are there but not recorded has its own files
// already.
func TestGitHub_settingsNotRecorded(t *testing.T) {
	w := newWorld(t)
	w.ready()
	dir := w.repo(t, "api", map[string]string{module: "older\n"})
	p := plan(t, w.options(t, dir))
	wants(t, describe(p), "add github/settings version 1", "replacing "+module)
	if text := describe(p); strings.Contains(text, "first") || len(p.Leave) != 0 {
		t.Errorf("starters: %s", text)
	}
}

func TestGitHub_requiredChecks(t *testing.T) {
	w := newWorld(t)
	w.ready()
	dir := w.repo(t, "podcast-creator", map[string]string{
		".fripouille.yml":              "components: {}\nnot_required: [site.yml]\n",
		".github/workflows/ci.yml":     "on: pull_request\njobs:\n  build: { name: Build & Test }\n",
		".github/workflows/lint.yml":   "on: pull_request\njobs:\n  lint: { name: Lint }\n",
		".github/workflows/site.yml":   "on: pull_request\njobs:\n  site: {}\n",
		".github/workflows/broken.yml": "on: [\n",
	})
	apply(t, plan(t, w.options(t, dir)))
	wants(t, git(t, dir, "show", "frip/setup-github:infra/main.tf"), "required_checks = [\n    \"Build & Test\",\n    \"Lint\",\n  ]\n")
}

func (g *fakeGitHub) LatestCommit(context.Context, string, string) (string, error) {
	return "", errors.New("not asked in these tests")
}
