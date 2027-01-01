package provision_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gotofritz/fripouille/internal/ghx"
	"github.com/gotofritz/fripouille/internal/provision"
	"github.com/gotofritz/fripouille/internal/pulls"
)

func (g *fakeGitHub) SignedIn(context.Context) error { return g.signedOut }

func (g *fakeGitHub) OpenPulls(_ context.Context, repo string, _ ...string) ([]string, error) {
	if url := g.open[repo]; url != "" {
		return []string{url}, nil
	}
	return nil, nil
}

func (g *fakeGitHub) RequiredChecks(context.Context, string, string) ([]string, error) {
	return nil, nil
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

// repo makes an instance, pushed to me/<name>.
func (o *online) repo(t *testing.T, name string, files map[string]string) string {
	t.Helper()
	dir := o.world.repo(t, name, files)
	bare := filepath.Join("me", name+".git")
	git(t, o.remotes, "init", "-q", "--bare", bare)
	git(t, filepath.Join(o.remotes, bare), "config", "receive.autogc", "false")
	git(t, dir, "push", "-q", "origin", "HEAD:main")
	return dir
}

func (o *online) options(t *testing.T, cwd string) provision.Options {
	t.Helper()
	opts := o.world.options(t, cwd)
	opts.Pulls = &pulls.Options{Git: opts.Git, GitHub: o.gh, Now: opts.Outside.Now, Sleep: func(context.Context, time.Duration) error { return nil }}
	return opts
}

func open(t *testing.T, p provision.Plan) *pulls.Pull {
	t.Helper()
	pull, err := provision.Apply(context.Background(), p, func(string) {})
	if err != nil {
		t.Fatal(err)
	}
	return pull
}

func checkout(t *testing.T, dir string) string {
	t.Helper()
	return git(t, dir, "status", "--porcelain", "-b") + git(t, dir, "for-each-ref", "refs/heads") + git(t, dir, "worktree", "list")
}

// @openspec provision#pull-request
// @openspec provision#older-files
// @openspec provision#work-in-progress
func TestPull_settings(t *testing.T) {
	o := newOnline(t)
	delete(o.gh.secrets, "TF_API_TOKEN")
	dir := o.repo(t, "worker", map[string]string{"infra/versions.tf": "old\n"})
	git(t, dir, "switch", "-q", "-c", "feature")
	put(t, dir, ".fripouille.yml", "half an edit\n")
	before := checkout(t, dir)

	p := plan(t, o.options(t, dir))
	if len(p.Steps) != 2 || !strings.Contains(p.Steps[0].Text, "TF_API_TOKEN") {
		t.Fatalf("steps = %s", describe(p))
	}
	wants(t, describe(p), "add github/settings version 1 in a pull request", "replaces infra/versions.tf", "it stays open")
	pull := open(t, p)
	wants(t, pull.LeaveOpen, "Terraform plan")
	pr := o.gh.pulls["me/worker"]
	if pr.Head != "frip/provision-2026-12-25-1" || pr.Base != "main" || pr.Title != "chore: frip provision: add github/settings version 1" {
		t.Errorf("pull request = %+v", pr)
	}
	wants(t, pr.Body, "From `frip provision`", "adds github/settings version 1", "replaces infra/versions.tf", "a first infra/imports.tf and infra/main.tf", "Terraform plan", "applies")
	if o.gh.secrets["TF_API_TOKEN"] != hcpToken {
		t.Error("no token was saved")
	}
	if after := checkout(t, dir); after != before {
		t.Errorf("the local copy changed:\n%s\nwas\n%s", after, before)
	}
}

func provisioned() map[string]string {
	return map[string]string{module: "resource {}\n", "infra/main.tf": "module \"x\" {}\n",
		".fripouille.yml": "components: {}\nsynced:\n  .:\n    github/settings: { version: 1, path: " + module + " }\n"}
}

// @openspec provision#only-tokens-to-renew
// @openspec provision#all-there
func TestPull_noFiles(t *testing.T) {
	o := newOnline(t)
	opts := o.options(t, o.repo(t, "luthor", provisioned()))
	if got := describe(plan(t, opts)); got != "" {
		t.Errorf("plan = %s", got)
	}
	opts.Outside.Renew = true
	if pull := open(t, plan(t, opts)); pull != nil || len(o.gh.pulls) != 0 || len(o.log) != 2 {
		t.Errorf("renewing: pull request %+v, did %v", pull, o.log)
	}
}

// @openspec provision#another-one-is-open
func TestPull_refusals(t *testing.T) {
	o := newOnline(t)
	busy := o.repo(t, "busy", nil)
	o.gh.open["me/busy"] = "https://github.com/me/busy/pull/9"
	unregistered := o.repo(t, "new", nil)
	git(t, unregistered, "rm", "-q", "--cached", ".fripouille.yml")
	git(t, unregistered, "commit", "-q", "-m", "x")
	git(t, unregistered, "push", "-q", "origin", "HEAD:main")
	alone := o.env.repo(t, "alone", nil)
	for dir, want := range map[string]string{busy: "https://github.com/me/busy/pull/9", unregistered: "commit and push it first", alone: "GitHub"} {
		if _, err := provision.Make(context.Background(), o.options(t, dir)); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("error = %v, want %q", err, want)
		}
	}
	if len(o.log)+len(o.gh.pulls) != 0 {
		t.Errorf("did %v", o.log)
	}
}

// The settings bring a shared workflow, which Dependabot has to leave alone.
func TestMake_dependabotBlock(t *testing.T) {
	const old = "updates:\n  # frip:begin tooling/dependabot\n  - package-ecosystem: npm\n    directory: /\n  # frip:end tooling/dependabot\n"
	w := newWorld(t)
	w.ready()
	dir := w.repo(t, "api", map[string]string{".github/dependabot.yml": old, ".github/workflows/ci.yml": "on: push\njobs: {}\n"})
	p := plan(t, w.options(t, dir))
	wants(t, describe(p), "works out the block of tooling/dependabot again")
	apply(t, p)
	wants(t, git(t, dir, "show", "frip/provision-2026-12-25-1:.github/dependabot.yml"), "exclude-paths", workflow)
}

func TestMake_worktree(t *testing.T) {
	w := newWorld(t)
	w.ready()
	dir := w.repo(t, "api/main", nil)
	git(t, dir, "remote", "set-url", "origin", "git@github.com:me/api.git")
	opts := w.options(t, dir)
	opts.Config.RootSubpath = "main"
	wants(t, apply(t, plan(t, opts)), filepath.Join(w.root, "api", "frip-provision-2026-12-25-1"))
}
