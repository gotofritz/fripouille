package setup_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/gotofritz/fripouille/internal/ghx"
	"github.com/gotofritz/fripouille/internal/gitx"
	"github.com/gotofritz/fripouille/internal/hub"
	"github.com/gotofritz/fripouille/internal/instance"
	"github.com/gotofritz/fripouille/internal/pulls"
	"github.com/gotofritz/fripouille/internal/setup"
)

func (g *fakeGitHub) SignedIn(context.Context) error { return g.signedOut }

func (g *fakeGitHub) OpenPulls(_ context.Context, repo string, _ ...string) ([]string, error) {
	if url := g.open[repo]; url != "" {
		return []string{url}, nil
	}
	return nil, nil
}

func (g *fakeGitHub) RequiredChecks(context.Context, string, string) ([]string, error) {
	return []string{"qa"}, nil
}

func (g *fakeGitHub) Plan(context.Context, string, string, string) (ghx.Plan, error) {
	return ghx.Plan{}, nil
}

func (g *fakeGitHub) OpenPullRequest(_ context.Context, repo string, pr ghx.PullRequest) (string, error) {
	g.pulls[repo] = pr
	return "https://github.com/" + repo + "/pull/1", nil
}

func (g *fakeGitHub) MergeWhenReady(context.Context, string, string) error { return nil }

// online is a world whose repositories are on a GitHub that git reaches in
// the folder remotes.
type online struct {
	*world
	remotes string
}

func newOnline(t *testing.T) *online {
	t.Helper()
	o := &online{world: newWorld(t), remotes: t.TempDir()}
	o.gh.open, o.gh.pulls = map[string]string{}, map[string]ghx.PullRequest{}
	ssh := filepath.Join(t.TempDir(), "ssh")
	// The last argument is the command to run on github.com.
	script := "#!/bin/sh\nfor c; do :; done\ncd '" + o.remotes + "' && exec sh -c \"$c\"\n"
	if err := os.WriteFile(ssh, []byte(script), 0o700); err != nil { //nolint:gosec // a script to run
		t.Fatal(err)
	}
	t.Setenv("GIT_SSH", ssh)
	t.Setenv("GIT_SSH_VARIANT", "simple")
	o.ready()
	return o
}

// repo makes an instance that the hub knows, pushed to me/<name>.
func (o *online) repo(t *testing.T, name string, files map[string]string) string {
	t.Helper()
	dir := o.world.repo(t, name, files)
	git(t, o.remotes, "init", "-q", "--bare", filepath.Join("me", name+".git"))
	// Or a push starts a gc there that outlives the test.
	git(t, o.remotes, "-C", filepath.Join("me", name+".git"), "config", "receive.autogc", "false")
	git(t, dir, "push", "-q", "origin", "HEAD:main")
	o.hub.Instances[name] = hub.Instance{Path: dir}
	if err := o.store.Commit(context.Background(), name, o.hub, nil); err != nil {
		t.Fatal(err)
	}
	return dir
}

func (o *online) options(t *testing.T, strandName, cwd string) setup.Options {
	t.Helper()
	opts := o.world.options(t, cwd)
	opts.Strand, opts.Root = strandNamed(t, strandName), o.root
	opts.Pulls = &pulls.Options{Git: gitx.NewRunner(), GitHub: o.gh, Now: opts.Outside.Now, Sleep: func(context.Context, time.Duration) error { return nil }}
	return opts
}

// show is the file at p on the branch of me/<name>'s pull request.
func (o *online) show(t *testing.T, name, p string) string {
	t.Helper()
	return git(t, filepath.Join(o.remotes, "me", name+".git"), "show", o.gh.pulls["me/"+name].Head+":"+p)
}

func open(t *testing.T, p setup.Plan) *pulls.Pull {
	t.Helper()
	pull, err := setup.Apply(context.Background(), p, func(string) {})
	if err != nil {
		t.Fatal(err)
	}
	return pull
}

func TestPull_workInProgress(t *testing.T) {
	o := newOnline(t)
	o.makeUnits(t)
	dir := o.repo(t, "worker", goRepo(map[string]string{"Makefile": "include mk/common.mk\ninclude mk/go.mk\n"}))
	git(t, dir, "switch", "-q", "-c", "feature")
	put(t, dir, "Makefile", "half an edit\n")
	put(t, dir, "mk/go.mk", "mine\n")
	put(t, dir, instance.FileName, "components: {}\n")
	before := checkout(t, dir) + git(t, dir, "for-each-ref", "refs/heads") + git(t, dir, "worktree", "list")

	p := plan(t, o.options(t, "make", dir))
	if p.Subject != "me/worker" {
		t.Errorf("subject = %q", p.Subject)
	}
	wants(t, describe(p), "add make/common version 1 and make/go version 2 in a pull request", "it merges by itself")
	pull := open(t, p)
	if after := checkout(t, dir) + git(t, dir, "for-each-ref", "refs/heads") + git(t, dir, "worktree", "list"); after != before {
		t.Errorf("the local copy changed:\n%s\nwas\n%s", after, before)
	}
	if pull == nil || pull.URL != "https://github.com/me/worker/pull/1" || pull.LeaveOpen != "" {
		t.Errorf("pull = %+v", pull)
	}
	pr := o.gh.pulls["me/worker"]
	if pr.Head != "frip/setup-make-2026-12-25-1" || pr.Base != "main" || pr.Title != "chore: frip setup make: add make/common version 1 and make/go version 2" {
		t.Errorf("pull request = %+v", pr)
	}
	wants(t, pr.Body, "make/common version 1", "make/go version 2")
	if strings.Contains(pr.Body, "left for you") || strings.Contains(pr.Body, "Terraform") {
		t.Errorf("description = %s", pr.Body)
	}
	if got := o.show(t, "worker", "mk/go.mk") + o.show(t, "worker", "Makefile"); got != goMK+"include mk/common.mk\ninclude mk/go.mk\n" {
		t.Errorf("the branch has %q", got)
	}
}

func TestPull_leftOpen(t *testing.T) {
	for name, tt := range map[string]struct {
		files      map[string]string
		body, open []string
	}{
		"first Makefile": {nil, []string{"a first Makefile"}, []string{"first Makefile"}},
		"lines to add": {map[string]string{"Makefile": "all:\n"},
			[]string{"before you merge", "Add these lines", "include mk/common.mk\ninclude mk/go.mk"}, []string{"what is left for you"}},
		"removed": {map[string]string{"Makefile": "include mk/*.mk\n", "mk/go/old.sh": "x\n"},
			[]string{"removes mk/go/old.sh"}, []string{"removes mk/go/old.sh"}},
	} {
		t.Run(name, func(t *testing.T) {
			o := newOnline(t)
			o.makeUnits(t)
			p := plan(t, o.options(t, "make", o.repo(t, "a", goRepo(tt.files))))
			wants(t, describe(p), "it stays open")
			pull := open(t, p)
			wants(t, pull.LeaveOpen, tt.open...)
			wants(t, o.gh.pulls["me/a"].Body, tt.body...)
		})
	}
}

func TestPull_component(t *testing.T) {
	o := newOnline(t)
	o.makeUnits(t)
	opts := o.options(t, "make", o.repo(t, "events", twoComponents()))
	opts.Component = "tools"
	open(t, plan(t, opts))
	if pr := o.gh.pulls["me/events"]; pr.Head != "frip/setup-make-tools-2026-12-25-1" {
		t.Errorf("pull request = %+v", pr)
	}
	wants(t, o.show(t, "events", "tools/Makefile"), "include mk/python.mk")
}

func TestPull_settings(t *testing.T) {
	o := newOnline(t)
	delete(o.gh.secrets, "TF_API_TOKEN")
	p := plan(t, o.options(t, "github", o.repo(t, "api", map[string]string{"infra/versions.tf": "old\n"})))
	if len(p.Steps) != 2 || !strings.Contains(p.Steps[0].Text, "TF_API_TOKEN") {
		t.Fatalf("steps = %s", describe(p))
	}
	pull := open(t, p)
	wants(t, pull.LeaveOpen, "Terraform plan")
	wants(t, o.gh.pulls["me/api"].Body, "github/settings version 1", "replaces infra/versions.tf", "a first infra/imports.tf and infra/main.tf", "Terraform plan", "applies")
	if o.gh.secrets["TF_API_TOKEN"] != hcpToken {
		t.Error("no token was saved")
	}
}

func TestPull_nothingToAdd(t *testing.T) {
	o := newOnline(t)
	dir := o.repo(t, "luthor", nil)
	// GitHub has the unit, and the local copy does not.
	git(t, dir, "switch", "-q", "-c", "other")
	put(t, dir, module, "resource {}\n")
	put(t, dir, "infra/main.tf", "module \"x\" {}\n")
	put(t, dir, instance.FileName, "components: {}\nsynced:\n  .:\n    github/settings: { version: 1, path: "+module+" }\n")
	git(t, dir, "add", ".")
	git(t, dir, "commit", "-q", "-m", "merged")
	git(t, dir, "push", "-q", "origin", "HEAD:main")
	git(t, dir, "switch", "-q", "-")

	opts := o.options(t, "github", dir)
	if p := plan(t, opts); len(p.Steps)+len(p.Leave) != 0 {
		t.Errorf("plan = %s", describe(p))
	}
	opts.Outside.Renew = true
	if pull := open(t, plan(t, opts)); pull != nil || len(o.gh.pulls) != 0 || len(o.log) != 2 {
		t.Errorf("renewing: pull request %+v, did %v", pull, o.log)
	}
}

func TestPull_refusals(t *testing.T) {
	o := newOnline(t)
	o.makeUnits(t)
	pushed := o.repo(t, "a", nil)
	unregistered := o.repo(t, "b", nil)
	git(t, unregistered, "rm", "-q", "--cached", instance.FileName)
	git(t, unregistered, "commit", "-q", "-m", "x")
	git(t, unregistered, "push", "-q", "origin", "HEAD:main")
	alone := o.env.repo(t, "c", nil)
	for _, tt := range []struct {
		name, dir, want string
		signedOut       error
	}{
		{"not registered on GitHub", unregistered, "commit and push it first", nil},
		{"no origin", alone, "GitHub", nil},
		{"not an instance", t.TempDir(), "not inside an instance", nil},
		{"signed out", pushed, "gh auth login", errors.New("run gh auth login")},
	} {
		for _, s := range []string{"make", "github"} {
			o.gh.signedOut = tt.signedOut
			if _, err := setup.Make(context.Background(), o.options(t, s, tt.dir)); err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("%s, %s: error = %v, want %q", tt.name, s, err, tt.want)
			}
		}
	}
	o.gh.signedOut = nil
	o.gh.open["me/a"] = "https://github.com/me/a/pull/9"
	if p := plan(t, o.options(t, "make", pushed)); len(p.Steps) != 0 || !strings.Contains(p.Skipped, "https://github.com/me/a/pull/9") {
		t.Errorf("with one open: %+v", p)
	}
}

func all(t *testing.T, opts setup.Options) map[string]setup.Plan {
	t.Helper()
	plans, err := setup.MakeAll(context.Background(), opts)
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]setup.Plan{}
	for _, p := range plans {
		out[p.Subject] = p
	}
	return out
}

func TestMakeAll(t *testing.T) {
	o := newOnline(t)
	o.repo(t, "lacks", nil)
	o.repo(t, "lacks-too", nil)
	o.repo(t, "has", map[string]string{module: "resource {}\n", "infra/main.tf": "module \"x\" {}\n",
		instance.FileName: "components: {}\nsynced:\n  .:\n    github/settings: { version: 1, path: " + module + " }\n"})
	o.repo(t, "without", map[string]string{instance.FileName: "components: {}\nnot_needed:\n  .: [github/settings]\n"})
	o.repo(t, "token", nil)
	o.repo(t, "private", nil)
	o.repo(t, "open", nil)
	gone := o.repo(t, "gone", nil)
	git(t, gone, "remote", "set-url", "origin", "git@github.com:me/nowhere.git")
	local := o.repo(t, "local", nil)
	git(t, local, "remote", "remove", "origin")
	o.gh.noToken, o.gh.private, o.gh.open["me/open"] = "me/token", "me/private", "https://github.com/me/open/pull/9"

	got := all(t, o.options(t, "github", o.root))
	if len(got) != 9 {
		t.Errorf("%d plans, want 9: %v", len(got), got)
	}
	for _, name := range []string{"me/lacks", "me/lacks-too"} {
		if p := got[name]; len(p.Steps) != 1 || p.Skipped != "" || p.Err != nil {
			t.Errorf("%s = %+v", name, p)
		}
		open(t, got[name])
	}
	if len(o.gh.pulls) != 2 || len(o.log) != 0 {
		t.Errorf("pull requests %v, did %v", o.gh.pulls, o.log)
	}
	if p := got["me/has"]; len(p.Steps)+len(p.Notes) != 0 || p.Skipped != "" || p.Err != nil {
		t.Errorf("has = %+v", p)
	}
	for name, want := range map[string]string{
		"me/without": "not_needed", "me/token": "frip setup github --pr in " + filepath.Join(o.root, "token"),
		"me/private": "private", "me/open": "https://github.com/me/open/pull/9", "local": "GitHub",
	} {
		if p := got[name]; len(p.Steps) != 0 || p.Err != nil || !strings.Contains(p.Skipped, want) {
			t.Errorf("%s = %+v, want it skipped with %q", name, p, want)
		}
	}
	if p := got["me/nowhere"]; p.Err == nil || p.Skipped != "" {
		t.Errorf("gone = %+v, want an error", p)
	}
}

func TestMakeAll_choice(t *testing.T) {
	o := newOnline(t)
	dir := o.repo(t, "a", nil)
	o.gh.variables = map[string]string{}
	o.hcp.orgs = []string{"one", "two"}
	opts := o.options(t, "github", o.root)
	opts.Outside.Pick = func(string, []string) (string, error) {
		t.Error("asked")
		return "one", nil
	}
	if p := all(t, opts)["me/a"]; !strings.Contains(p.Skipped, "one and two") || !strings.Contains(p.Skipped, "frip setup github --pr in "+dir) {
		t.Errorf("plan = %+v", p)
	}
}

// What concerns every repository stops the command.
func TestMakeAll_refusals(t *testing.T) {
	for want, change := range map[string]func(*online, *setup.Options){
		"gh auth login": func(o *online, _ *setup.Options) { o.gh.signedOut = errors.New("run gh auth login") },
		"terraform login": func(_ *online, opts *setup.Options) {
			opts.Outside.HCP = func() (setup.HCP, error) { return nil, errors.New("run terraform login") }
		},
		"frip adopt":  func(_ *online, opts *setup.Options) { opts.Store = newEnv(t).store },
		"--component": func(_ *online, opts *setup.Options) { opts.Component = "ui" },
	} {
		o := newOnline(t)
		o.repo(t, "a", nil)
		opts := o.options(t, "github", o.root)
		change(o, &opts)
		if _, err := setup.MakeAll(context.Background(), opts); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("error = %v, want %q", err, want)
		}
	}
}

func TestPull_pushRefused(t *testing.T) {
	o := newOnline(t)
	o.makeUnits(t)
	dir := o.repo(t, "a", goRepo(nil))
	hook := filepath.Join(o.remotes, "me", "a.git", "hooks", "pre-receive")
	put(t, filepath.Dir(hook), "pre-receive", "#!/bin/sh\nexit 1\n")
	if err := os.Chmod(hook, 0o700); err != nil { //nolint:gosec // a script to run
		t.Fatal(err)
	}
	pull, err := setup.Apply(context.Background(), plan(t, o.options(t, "make", dir)), func(string) {})
	if pull != nil || err == nil || !strings.Contains(err.Error(), "push frip/setup-make-2026-12-25-1") {
		t.Errorf("pull = %+v, error = %v", pull, err)
	}
	if !reflect.DeepEqual(o.gh.pulls, map[string]ghx.PullRequest{}) {
		t.Errorf("pull requests = %v", o.gh.pulls)
	}
}

// Sharing a workflow takes no Terraform login, no token and no public
// repository.
func TestMakeAll_oneUnit(t *testing.T) {
	o := newOnline(t)
	o.titleCheck(t)
	o.repo(t, "lacks", nil)
	o.repo(t, "own", map[string]string{titleFile: "mine\n"})
	o.repo(t, "without", map[string]string{instance.FileName: "components: {}\nnot_needed:\n  .: [github/pr-title]\n"})
	o.repo(t, "private", nil)
	o.repo(t, "token", nil)
	o.gh.private, o.gh.noToken = "me/private", "me/token"
	opts := o.options(t, "github", o.root)
	opts.Unit = "pr-title"
	opts.Outside.HCP = func() (setup.HCP, error) { return nil, errors.New("asked HCP Terraform") }
	got := all(t, opts)
	for _, name := range []string{"lacks", "private", "token", "own"} {
		p := got["me/"+name]
		if len(p.Steps) != 1 || p.Skipped != "" || p.Err != nil {
			t.Errorf("%s = %+v", name, p)
			continue
		}
		pull := open(t, p)
		if name == "own" {
			wants(t, pull.LeaveOpen, "replaces "+titleFile)
			wants(t, o.gh.pulls["me/own"].Body, "adds github/pr-title version 1", "replaces "+titleFile)
		} else if pull.LeaveOpen != "" {
			t.Errorf("%s stays open: %s", name, pull.LeaveOpen)
		}
		if got := o.show(t, name, titleFile); got != "shared\n" {
			t.Errorf("%s has %q", name, got)
		}
	}
	if p := got["me/without"]; !strings.Contains(p.Skipped, "github/pr-title is under not_needed") {
		t.Errorf("without = %+v", p)
	}
}

func TestMakeAll_unitOfALanguage(t *testing.T) {
	o := newOnline(t)
	o.version(t, "github/audit-go", 1, map[string]string{".github/workflows/audit-go.yml": "go\n"})
	o.repo(t, "api", map[string]string{"cmd/api/go.mod": "module x\n"})
	o.repo(t, "shop", map[string]string{"pyproject.toml": ""})
	opts := o.options(t, "github", o.root)
	opts.Unit = "audit-go"
	got := all(t, opts)
	if p := got["me/api"]; p.Brief != "adds github/audit-go" || len(p.Steps) != 1 {
		t.Errorf("api = %+v", p)
	}
	shop := got["me/shop"]
	if _, ok := shop.DoWithout(); ok || len(shop.Steps) != 0 || shop.Skipped != "" || shop.Err != nil {
		t.Errorf("shop = %+v", shop)
	}
}

func TestMakeAll_retry(t *testing.T) {
	const (
		retry, helper = ".github/workflows/retry.yml", ".github/scripts/retry-without-runner.sh"
		mac           = "on: push\njobs:\n  t: { runs-on: xcode-27 }\n"
		linux         = "on: push\njobs:\n  t: { runs-on: ubuntu-latest }\n"
	)
	o := newOnline(t)
	o.version(t, "github/retry", 1, map[string]string{retry: "shared\n", helper: "shared\n"})
	luthor := o.repo(t, "luthor", map[string]string{".github/workflows/ci.yml": mac, retry: "own\n"})
	yarkie := o.repo(t, "yarkie", map[string]string{".github/workflows/ci.yml": linux})
	o.repo(t, "timbuktu", map[string]string{".github/workflows/ci.yml": mac})
	put(t, yarkie, ".github/workflows/ci.yml", mac) // not on GitHub

	opts := o.options(t, "github", o.root)
	opts.Unit = "retry"
	got := all(t, opts)
	if p := got["me/timbuktu"]; p.Brief != "adds github/retry" {
		t.Errorf("timbuktu = %+v", p)
	}
	yarkiePlan := got["me/yarkie"]
	if _, ok := yarkiePlan.DoWithout(); ok || len(yarkiePlan.Steps)+len(yarkiePlan.Notes) != 0 {
		t.Errorf("yarkie = %+v, want nothing", yarkiePlan)
	}

	opts = o.options(t, "github", luthor)
	opts.Unit = "retry"
	pull := open(t, plan(t, opts))
	if pull.LeaveOpen == "" {
		t.Errorf("pull = %+v, want it left open", pull)
	}
	for _, p := range []string{retry, helper} {
		if text := o.show(t, "luthor", p); strings.TrimSpace(text) != "shared" {
			t.Errorf("%s = %q", p, text)
		}
	}
}

func TestMake_noMacOSJob(t *testing.T) {
	w := newWorld(t)
	w.version(t, "github/retry", 1, map[string]string{".github/workflows/retry.yml": "shared\n"})
	opts := w.options(t, w.repo(t, "yarkie", nil))
	offline(t, w, &opts)
	opts.Unit = "retry"
	if p := plan(t, opts); len(p.Steps)+len(p.Notes)+len(p.Leave) != 0 {
		t.Errorf("plan = %s, want nothing", describe(p))
	}
}

func TestDoWithout(t *testing.T) {
	o := newOnline(t)
	o.titleCheck(t)
	o.repo(t, "lacks", map[string]string{instance.FileName: "components: {} # none yet\n"})
	o.repo(t, "own", map[string]string{titleFile: "mine\n"})
	opts := o.options(t, "github", o.root)
	opts.Unit = "pr-title"
	got := all(t, opts)
	for name, brief := range map[string]string{
		"lacks": "adds github/pr-title", "own": "adds github/pr-title, replacing " + titleFile,
	} {
		p := got["me/"+name]
		if p.Brief != brief {
			t.Errorf("%s: brief = %q, want %q", name, p.Brief, brief)
		}
		w, ok := p.DoWithout()
		if !ok || w.Subject != p.Subject || !w.NotNeeded || w.Brief != "records github/pr-title as not needed" || len(w.Steps) != 1 {
			t.Fatalf("%s: DoWithout = %+v, %v", name, w, ok)
		}
		wants(t, w.Steps[0].Text, "record github/pr-title as not needed in a pull request")
		pull := open(t, w)
		if pull.LeaveOpen != "" {
			t.Errorf("%s stays open: %s", name, pull.LeaveOpen)
		}
		pr := o.gh.pulls["me/"+name]
		if pr.Title != "chore: frip setup github: do without github/pr-title" || !strings.HasPrefix(pr.Head, "frip/setup-github-") {
			t.Errorf("%s: pull request = %+v", name, pr)
		}
		wants(t, pr.Body, "records github/pr-title as not needed")
		remote := filepath.Join(o.remotes, "me", name+".git")
		if changed := strings.TrimSpace(git(t, remote, "diff", "--name-only", "main", pr.Head)); changed != instance.FileName {
			t.Errorf("%s: changed %s", name, changed)
		}
	}
	if yml := o.show(t, "lacks", instance.FileName); yml != "components: {} # none yet\nnot_needed:\n  .: [github/pr-title]\n" {
		t.Errorf("file = %q", yml)
	}

	// Once it is merged, the repository is left out.
	remote := filepath.Join(o.remotes, "me", "lacks.git")
	git(t, remote, "update-ref", "refs/heads/main", o.gh.pulls["me/lacks"].Head)
	if p := all(t, opts)["me/lacks"]; !strings.Contains(p.Skipped, "not_needed") {
		t.Errorf("after the merge: %+v", p)
	}
}

// A plan without units has nothing to do without.
func TestDoWithout_noUnit(t *testing.T) {
	o := newOnline(t)
	dir := o.repo(t, "a", map[string]string{module: "resource {}\n",
		instance.FileName: "components: {}\nsynced:\n  .:\n    github/settings: { version: 1, path: " + module + " }\n"})
	p := plan(t, o.options(t, "github", dir))
	if len(p.Steps) != 1 || p.Brief != "adds a first infra/imports.tf and infra/main.tf" {
		t.Fatalf("plan = %+v", p)
	}
	if _, ok := p.DoWithout(); ok {
		t.Error("it can do without a unit it has")
	}
}
