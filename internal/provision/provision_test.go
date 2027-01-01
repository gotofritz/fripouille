package provision_test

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
	"github.com/gotofritz/fripouille/internal/gitx"
	"github.com/gotofritz/fripouille/internal/hcp"
	"github.com/gotofritz/fripouille/internal/provision"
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
	signedOut error
	open      map[string]string
	pulls     map[string]ghx.PullRequest
	private   string // repositories that are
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

func (g *fakeGitHub) Secrets(context.Context, string) ([]string, error) {
	var out []string
	for n := range g.secrets {
		out = append(out, n)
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

// world is everything frip provision works with.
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

func (w *world) options(t *testing.T, cwd string) provision.Options {
	t.Helper()
	return provision.Options{
		Cwd: cwd, Git: gitx.NewRunner(), Store: w.store,
		Outside: provision.Outside{
			GitHub: w.gh, Writer: w.gh, HCP: func() (provision.HCP, error) { return w.hcp, nil },
			Open: func(url string) { w.opened = append(w.opened, url) },
			Now:  func() time.Time { return time.Date(2026, 12, 25, 22, 0, 0, 0, time.UTC) },
		},
	}
}

func (w *world) ready() {
	w.gh.variables = map[string]string{"TF_CLOUD_ORGANIZATION": "me-org", "TF_WORKSPACE": "ws"}
	w.gh.secrets = map[string]string{"TF_API_TOKEN": "old", "TF_GITHUB_TOKEN": "old"}
	w.hcp.workspaces["me-org/ws"] = &hcp.Workspace{ID: "ws-1", Mode: hcp.ModeLocal, Resources: 5}
}

// @openspec provision#nothing-there
func TestMake_nothingThere(t *testing.T) {
	w := newWorld(t)
	w.gh.rulesets = []ghx.Ruleset{{ID: 9, Name: "protect-main", Include: []string{"~DEFAULT_BRANCH"}, Checks: []string{"qa"}}}
	dir := w.repo(t, "miyagi", map[string]string{"infra/versions.tf": "old\n", workflow: "name: Terraform\n"})
	p := plan(t, w.options(t, dir))
	if p.Repo != "me/miyagi" || !p.Asks {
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
		"add github/settings version 1 on a new branch",
	}; !reflect.DeepEqual(steps, want) {
		t.Errorf("steps =\n%s\nwant\n%s", strings.Join(steps, "\n"), strings.Join(want, "\n"))
	}
	wants(t, describe(p), "adds a first infra/imports.tf and infra/main.tf", "replaces infra/versions.tf")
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
	wants(t, said, w.opened[0], "only miyagi", "2027-12-20", "frip/provision-2026-12-25-1")
	if strings.Contains(said+describe(p), hcpToken) {
		t.Error("the token is shown")
	}
	wants(t, git(t, dir, "show", "frip/provision-2026-12-25-1:infra/main.tf"), `"Katas"`, `"qa"`)
	wants(t, git(t, dir, "show", "frip/provision-2026-12-25-1:infra/imports.tf"), "miyagi:9")
	if got := git(t, dir, "show", "frip/provision-2026-12-25-1:infra/versions.tf"); got != "terraform {}\n" {
		t.Errorf("versions.tf = %s", got)
	}
	git(t, dir, "merge", "-q", "--ff-only", "frip/provision-2026-12-25-1")
	if p := plan(t, w.options(t, dir)); len(p.Steps)+len(p.Leave) != 0 || p.Asks {
		t.Errorf("after the merge: %s", describe(p))
	}
}

func TestMake_olderTerraform(t *testing.T) {
	w := newWorld(t)
	w.ready()
	dir := w.repo(t, "luthor", map[string]string{"infra/repository.tf": "resource \"github_repository\" \"this\" {\n}\n"})
	p := plan(t, w.options(t, dir))
	wants(t, describe(p), "infra/repository.tf", `module "luthor"`, "import {")
	apply(t, p)
	if got := files(t, dir, "frip/provision-2026-12-25-1"); slices.Contains(got, "infra/main.tf") || !slices.Contains(got, module) {
		t.Errorf("branch has %v", got)
	}
}

// @openspec provision#partly-there
func TestMake_onlyWhatIsMissing(t *testing.T) {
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

func TestMake_names(t *testing.T) {
	remote := func(resources int) *hcp.Workspace {
		return &hcp.Workspace{ID: "ws-9", Mode: "remote", Resources: resources}
	}
	for _, tc := range []struct {
		name    string
		repo    string
		change  func(*world, *provision.Outside)
		want    string
		wantErr string
	}{
		{"dots", "me.github.io", nil, "workspace me-github-io-workspace in me-org", ""},
		{"flags", "api", func(w *world, o *provision.Outside) { w.hcp.orgs, o.Org, o.Workspace = []string{"a", "b"}, "b", "x" }, "workspace x in b", ""},
		{"picked", "api", func(w *world, o *provision.Outside) {
			w.hcp.orgs = []string{"a", "b"}
			o.Pick = func(_ string, names []string) (string, error) { return names[1], nil }
		}, "in b", ""},
		{"no one to pick", "api", func(w *world, _ *provision.Outside) { w.hcp.orgs = []string{"a", "b"} }, "", "--org"},
		{"no organization", "api", func(w *world, _ *provision.Outside) { w.hcp.orgs = nil }, "", "no organization"},
		{"organization of someone else", "api", func(_ *world, o *provision.Outside) { o.Org = "them" }, "", "them"},
		{"org against the variable", "api", func(w *world, o *provision.Outside) { w.ready(); o.Org = "other" }, "", "TF_CLOUD_ORGANIZATION is me-org"},
		{"workspace against the variable", "api", func(w *world, o *provision.Outside) { w.ready(); o.Workspace = "other" }, "", "TF_WORKSPACE is ws"},
		{"another repository's", "api", func(w *world, o *provision.Outside) {
			o.Workspace = "griot-workspace"
			w.hcp.workspaces["me-org/griot-workspace"] = remote(4)
		}, "", "griot-workspace"},
		{"an empty one", "api", func(w *world, _ *provision.Outside) { w.hcp.workspaces["me-org/api-workspace"] = remote(0) }, "change the HCP Terraform workspace api-workspace in me-org from remote to Local mode", ""},
		{"its own, in remote mode", "api", func(w *world, _ *provision.Outside) { w.ready(); w.hcp.workspaces["me-org/ws"] = remote(4) }, "workspace ws in me-org from remote to Local mode", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorld(t)
			opts := w.options(t, w.repo(t, tc.repo, nil))
			if tc.change != nil {
				tc.change(w, &opts.Outside)
			}
			p, err := provision.Make(context.Background(), opts)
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

// @openspec provision#private-repository
// @openspec provision#no-login
// @openspec provision#not-needed
func TestMake_refusals(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change func(*testing.T, *world, string, *provision.Options)
		want   string
	}{
		{"private", func(_ *testing.T, w *world, _ string, _ *provision.Options) { w.gh.repo.Public = false }, "public repository: on GitHub's free plan a private one has no rulesets. To do without them, put github/settings under not_needed"},
		{"not an admin", func(_ *testing.T, w *world, _ string, _ *provision.Options) { w.gh.repo.Admin = false }, "admin"},
		{"signed out", func(_ *testing.T, w *world, _ string, _ *provision.Options) {
			w.gh.err = errors.New("gh is not signed in")
		}, "gh is not signed in"},
		{"no HCP login", func(_ *testing.T, _ *world, _ string, o *provision.Options) {
			o.Outside.HCP = func() (provision.HCP, error) { return nil, errors.New("run terraform login") }
		}, "run terraform login"},
		{"no origin", func(t *testing.T, _ *world, dir string, _ *provision.Options) {
			git(t, dir, "remote", "remove", "origin")
		}, "gh repo create"},
		{"not needed", func(t *testing.T, _ *world, dir string, _ *provision.Options) {
			put(t, dir, ".fripouille.yml", "components: {}\nnot_needed:\n  .: [github/settings]\n")
			git(t, dir, "commit", "-q", "-am", "no")
		}, "not_needed"},
		{"not committed", func(t *testing.T, _ *world, dir string, _ *provision.Options) {
			put(t, dir, ".fripouille.yml", "components: {}\n")
		}, ".fripouille.yml has changes that are not committed"},
		{"not in a repository", func(t *testing.T, _ *world, _ string, o *provision.Options) { o.Cwd = t.TempDir() }, "run frip provision in the repository"},
		{"not in the store", func(t *testing.T, _ *world, _ string, o *provision.Options) { o.Store = newEnv(t).store }, "frip adopt github settings"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorld(t)
			dir := w.repo(t, "api", nil)
			opts := w.options(t, dir)
			tc.change(t, w, dir, &opts)
			if _, err := provision.Make(context.Background(), opts); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("error = %v, want %q", err, tc.want)
			}
			if len(w.log) != 0 {
				t.Errorf("did %v", w.log)
			}
		})
	}
}

// @openspec provision#secret-refused
// @openspec provision#run-again
func TestMake_interrupted(t *testing.T) {
	w := newWorld(t)
	dir := w.repo(t, "api", nil)
	w.gh.fail = "TF_API_TOKEN"
	_, err := provision.Apply(context.Background(), plan(t, w.options(t, dir)), func(string) {})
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
	if _, err := provision.Apply(context.Background(), plan(t, w.options(t, dir)), func(string) {}); err == nil {
		t.Fatal("no error")
	}
	w.gh.fail = ""
	p := plan(t, w.options(t, dir))
	if len(p.Steps) != 2 || !strings.Contains(p.Steps[0].Text, "TF_GITHUB_TOKEN") || !strings.Contains(p.Steps[1].Text, "on a new branch") {
		t.Errorf("the rest = %s", describe(p))
	}
	apply(t, p)
}

// A repository whose settings are there but not recorded has its own files
// already.
func TestMake_settingsNotRecorded(t *testing.T) {
	w := newWorld(t)
	w.ready()
	dir := w.repo(t, "api", map[string]string{module: "older\n"})
	p := plan(t, w.options(t, dir))
	wants(t, describe(p), "add github/settings version 1", "replaces "+module)
	if text := describe(p); strings.Contains(text, "first") || len(p.Leave) != 0 {
		t.Errorf("starters: %s", text)
	}
}

// @openspec provision#nothing-required-yet
func TestMake_requiredChecks(t *testing.T) {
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
	wants(t, git(t, dir, "show", "frip/provision-2026-12-25-1:infra/main.tf"), "required_checks = [\n    \"Build & Test\",\n    \"Lint\",\n  ]\n")
}
