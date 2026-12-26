package update_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gotofritz/fripouille/internal/ghx"
	"github.com/gotofritz/fripouille/internal/instance"
	"github.com/gotofritz/fripouille/internal/update"
)

// github is a GitHub whose repositories are bare ones in a folder. The rest
// it answers from its fields, by "owner/name".
type github struct {
	root      string
	signedOut error
	open      map[string][]string
	checks    map[string][]string
	// plans are the answers to each question about a plan; the last stays.
	plans      map[string][]ghx.Plan
	planErrors map[string]int // failures before the first answer
	refusePull map[string]bool
	refuseAuto map[string]bool
	pulls      map[string]ghx.PullRequest
	merged     map[string]string // the commit, by the pull request's address
}

func (g *github) SignedIn(context.Context) error { return g.signedOut }

func (g *github) Repository(_ context.Context, repo string) (ghx.Repository, error) {
	return ghx.Repository{FullName: repo, DefaultBranch: "main"}, nil
}

func (g *github) OpenPulls(_ context.Context, repo, prefix string) ([]string, error) {
	if prefix != "frip/update-" {
		return nil, errors.New("wrong prefix " + prefix)
	}
	return g.open[repo], nil
}

func (g *github) RequiredChecks(_ context.Context, repo, branch string) ([]string, error) {
	if branch != "main" {
		return nil, errors.New("wrong branch " + branch)
	}
	return g.checks[repo], nil
}

func (g *github) Plan(_ context.Context, repo, file, commit string) (ghx.Plan, error) {
	if file != "terraform.yml" || len(commit) < 40 {
		return ghx.Plan{}, errors.New("wrong question")
	}
	if g.planErrors[repo] > 0 {
		g.planErrors[repo]--
		return ghx.Plan{}, errors.New("GitHub cannot be reached")
	}
	left := g.plans[repo]
	if len(left) == 0 {
		return ghx.Plan{}, errors.New("GitHub cannot be reached")
	}
	if len(left) > 1 {
		g.plans[repo] = left[1:]
	}
	return left[0], nil
}

func (g *github) OpenPullRequest(_ context.Context, repo string, pr ghx.PullRequest) (string, error) {
	if g.refusePull[repo] {
		return "", errors.New("GitHub answered with HTTP 422")
	}
	g.pulls[repo] = pr
	return pullURL(repo), nil
}

func (g *github) MergeWhenReady(_ context.Context, url, commit string) error {
	if g.refuseAuto[url] {
		return errors.New("GitHub refused: Auto merge is not allowed for this repository")
	}
	g.merged[url] = commit
	return nil
}

func pullURL(repo string) string { return "https://github.com/" + repo + "/pull/1" }

func newGitHub(t *testing.T) *github {
	t.Helper()
	g := &github{root: t.TempDir(), open: map[string][]string{}, checks: map[string][]string{}, plans: map[string][]ghx.Plan{},
		planErrors: map[string]int{}, refusePull: map[string]bool{}, refuseAuto: map[string]bool{}, pulls: map[string]ghx.PullRequest{}, merged: map[string]string{}}
	// git reaches git@github.com:<repo>.git through this instead of ssh: the
	// last argument is the command to run there.
	ssh := filepath.Join(t.TempDir(), "ssh")
	write(t, ssh, "#!/bin/sh\nfor c; do :; done\ncd '"+g.root+"' && exec sh -c \"$c\"\n")
	if err := os.Chmod(ssh, 0o700); err != nil { //nolint:gosec // a script to run
		t.Fatal(err)
	}
	t.Setenv("GIT_SSH", ssh)
	t.Setenv("GIT_SSH_VARIANT", "simple")
	return g
}

// publish gives the repository at dir the origin me/<name> on g, with main
// as it is in dir now.
func (g *github) publish(t *testing.T, dir, name string) string {
	t.Helper()
	bare := filepath.Join(g.root, "me", name+".git")
	if err := os.MkdirAll(filepath.Dir(bare), 0o755); err != nil {
		t.Fatal(err)
	}
	git(t, g.root, "init", "-q", "--bare", bare)
	git(t, dir, "remote", "add", "origin", "git@github.com:me/"+name+".git")
	git(t, dir, "push", "-q", "origin", "HEAD:main")
	return bare
}

func (g *github) branches(t *testing.T, name string) string {
	t.Helper()
	return git(t, filepath.Join(g.root, "me", name+".git"), "branch", "--list", "--format=%(refname:short)", "frip/*")
}

// prOpts are e's options for --pr, with a clock that only waiting moves.
func (e *env) prOpts(g *github) update.Options {
	o := e.opts(e.root)
	now := o.Now()
	o.Pulls, o.GitHub = true, g
	o.Now = func() time.Time { return now }
	o.Sleep = func(_ context.Context, d time.Duration) error { now = now.Add(d); return nil }
	return o
}

// open plans and opens the pull requests of every instance.
func open(t *testing.T, o update.Options) (update.Plan, []update.Pull, map[string]error) {
	t.Helper()
	p, err := update.Make(context.Background(), o)
	if err != nil {
		t.Fatal(err)
	}
	var pulls []update.Pull
	failed := map[string]error{}
	for _, ip := range p.Instances {
		if len(ip.Files) == 0 {
			continue
		}
		pull, err := update.Open(context.Background(), o, ip)
		if err != nil {
			failed[ip.Name] = err
			continue
		}
		pulls = append(pulls, pull)
	}
	return p, pulls, failed
}

func merge(t *testing.T, o update.Options, pulls []update.Pull) map[string]update.Outcome {
	t.Helper()
	got := map[string]update.Outcome{}
	err := update.Merge(context.Background(), o, pulls, func(out update.Outcome) error {
		got[out.Pull.Name] = out
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return got
}

// behind is an instance at version 3 of make/go, while the store has 4.
func behind(t *testing.T, e *env, name string) string {
	t.Helper()
	return e.instance(t, name, map[string]string{"mk/go.mk": localMK}, "{ version: 3, path: mk/go.mk }")
}

func goEnv(t *testing.T) *env {
	t.Helper()
	e := newEnv(t)
	e.version(t, 3, map[string]string{"go.mk": v3MK})
	e.version(t, 4, map[string]string{"go.mk": v4MK})
	return e
}

func state(t *testing.T, dir string) string {
	t.Helper()
	return git(t, dir, "for-each-ref", "refs/heads") + git(t, dir, "status", "--porcelain") + git(t, dir, "symbolic-ref", "HEAD") + git(t, dir, "worktree", "list")
}

func TestPulls_localMainBehindWithWorkInProgress(t *testing.T) {
	e, g := goEnv(t), newGitHub(t)
	dir := behind(t, e, "a")
	bare := g.publish(t, dir, "a")
	// GitHub gets a commit that dir does not have.
	other := filepath.Join(t.TempDir(), "other")
	git(t, t.TempDir(), "clone", "-q", "-b", "main", bare, other)
	write(t, filepath.Join(other, "newer.txt"), "x")
	git(t, other, "add", ".")
	git(t, other, "commit", "-q", "-m", "newer")
	git(t, other, "push", "-q", "origin", "HEAD:main")
	git(t, dir, "switch", "-q", "-c", "feature")
	write(t, filepath.Join(dir, "mk/go.mk"), "half an edit\n")
	before := state(t, dir)

	p, pulls, failed := open(t, e.prOpts(g))
	if len(failed) != 0 || len(pulls) != 1 {
		t.Fatalf("pulls = %+v, failed %v", pulls, failed)
	}
	if u := only(t, p).Uncommitted; len(u) != 0 {
		t.Errorf("uncommitted = %v: they do not matter here", u)
	}
	if after := state(t, dir); after != before {
		t.Errorf("the local copy changed:\n%s\nwas\n%s", after, before)
	}
	if got := read(t, filepath.Join(dir, "mk/go.mk")); got != "half an edit\n" {
		t.Errorf("the edit in progress is now %q", got)
	}
	const branch = "frip/update-2026-12-25-1"
	if got := git(t, bare, "diff", "--name-only", "main", branch); got != ".fripouille.yml\nmk/go.mk\n" {
		t.Errorf("the branch changes %q", got)
	}
	if got := git(t, bare, "rev-parse", branch+"^", "main"); strings.Count(got, strings.Fields(got)[0]) != 2 {
		t.Errorf("the branch does not start from GitHub's main: %s", got)
	}
	if got := git(t, bare, "show", branch+":mk/go.mk"); !strings.Contains(got, "--fix") || !strings.Contains(got, "every test") {
		t.Errorf("mk/go.mk = %q", got)
	}
	pr := g.pulls["me/a"]
	if pr.Head != branch || pr.Base != "main" || pr.Title != "chore: frip update make/go to v4" || !strings.Contains(pr.Body, "`make/go` 3 to 4") || strings.Contains(pr.Body, "Terraform") {
		t.Errorf("pull request = %+v", pr)
	}
	if pulls[0].URL != pullURL("me/a") {
		t.Errorf("address = %q", pulls[0].URL)
	}
}

func TestPulls_alreadyUpdatedOnGitHub(t *testing.T) {
	e, g := goEnv(t), newGitHub(t)
	dir := behind(t, e, "a")
	g.publish(t, dir, "a")
	git(t, dir, "switch", "-q", "-c", "newer")
	write(t, filepath.Join(dir, instance.FileName), strings.Replace(read(t, filepath.Join(dir, instance.FileName)), "version: 3", "version: 4", 1))
	git(t, dir, "commit", "-q", "-am", "updated")
	git(t, dir, "push", "-q", "origin", "HEAD:main")
	git(t, dir, "switch", "-q", "main")
	if p, _, _ := open(t, e.prOpts(g)); len(only(t, p).Files) != 0 {
		t.Errorf("files = %v, want none", only(t, p).Files)
	}
}

func TestPulls_branchNumberTaken(t *testing.T) {
	e, g := goEnv(t), newGitHub(t)
	dir := behind(t, e, "a")
	g.publish(t, dir, "a")
	git(t, dir, "push", "-q", "origin", "HEAD:refs/heads/frip/update-2026-12-25-1")
	if _, _, failed := open(t, e.prOpts(g)); len(failed) != 0 || g.pulls["me/a"].Head != "frip/update-2026-12-25-2" {
		t.Errorf("head = %q, failed %v", g.pulls["me/a"].Head, failed)
	}
}

func TestPulls_oneAlreadyOpen(t *testing.T) {
	e, g := goEnv(t), newGitHub(t)
	g.publish(t, behind(t, e, "a"), "a")
	g.open["me/a"] = []string{pullURL("me/a")}
	p, pulls, _ := open(t, e.prOpts(g))
	if ip := only(t, p); ip.OpenPull != pullURL("me/a") || len(ip.Files) != 0 || len(pulls) != 0 {
		t.Errorf("plan = %+v, pulls %+v", ip, pulls)
	}
}

func TestPulls_onlyConflicts(t *testing.T) {
	e, g := goEnv(t), newGitHub(t)
	dir := e.instance(t, "a", map[string]string{"mk/go.mk": strings.Replace(v3MK, "the tests", "my tests", 1)}, "{ version: 3, path: mk/go.mk }")
	g.publish(t, dir, "a")
	p, pulls, _ := open(t, e.prOpts(g))
	if ip := only(t, p); len(ip.Units) != 1 || len(ip.Units[0].Conflicts) != 1 || len(pulls) != 0 || g.branches(t, "a") != "" {
		t.Errorf("plan = %+v, pulls %+v", ip, pulls)
	}
}

func TestPulls_failures(t *testing.T) {
	e, g := goEnv(t), newGitHub(t)
	refuse := filepath.Join(g.publish(t, behind(t, e, "a"), "a"), "hooks", "pre-receive")
	write(t, refuse, "#!/bin/sh\nexit 1\n")
	if err := os.Chmod(refuse, 0o700); err != nil { //nolint:gosec // a script to run
		t.Fatal(err)
	}
	g.publish(t, behind(t, e, "b"), "b")
	behind(t, e, "c") // no origin
	g.publish(t, behind(t, e, "d"), "d")
	g.refusePull["me/d"] = true
	f := behind(t, e, "f")
	git(t, f, "remote", "add", "origin", "git@github.com:me/f.git") // not there

	p, pulls, failed := open(t, e.prOpts(g))
	if len(pulls) != 1 || pulls[0].Name != "b" {
		t.Errorf("pulls = %+v, want b's", pulls)
	}
	if failed["a"] == nil || !strings.Contains(failed["a"].Error(), "push") {
		t.Errorf("a: %v", failed["a"])
	}
	const compare = "https://github.com/me/d/compare/main...frip/update-2026-12-25-1?expand=1"
	if err := failed["d"]; err == nil || !strings.Contains(err.Error(), "HTTP 422") || !strings.Contains(err.Error(), compare) {
		t.Errorf("d: %v", err)
	}
	byName := map[string]update.InstancePlan{}
	for _, ip := range p.Instances {
		byName[ip.Name] = ip
	}
	if c := byName["c"]; c.Err != nil || len(c.Warnings) != 1 || !strings.Contains(c.Warnings[0], "GitHub") {
		t.Errorf("c = %+v, want a warning only", c)
	}
	if byName["f"].Err == nil {
		t.Error("f: no error for a repository that cannot be fetched")
	}
}

func TestPulls_signedOut(t *testing.T) {
	e, g := goEnv(t), newGitHub(t)
	g.publish(t, behind(t, e, "a"), "a")
	g.signedOut = errors.New("gh is not signed in: run gh auth login")
	if _, err := update.Make(context.Background(), e.prOpts(g)); !errors.Is(err, g.signedOut) {
		t.Errorf("error = %v", err)
	}
}

// settingsInstance is behind on github/settings. With current, it already has
// version 2's content and only its number is behind.
func settingsInstance(t *testing.T, e *env, g *github, name string, current bool) {
	t.Helper()
	files := map[string]string{moduleMain: "a\n", "infra/versions.tf": "v\n", workflow: "one\n", instance.FileName: settingsYML}
	if current {
		files[moduleMain], files[workflow] = "b\n", "two\n"
	}
	g.publish(t, e.instance(t, name, files, ""), name)
}

func TestMerge(t *testing.T) {
	e, g := settingsEnv(t), newGitHub(t)
	e.version(t, 3, map[string]string{"go.mk": v3MK})
	e.version(t, 4, map[string]string{"go.mk": v4MK})
	const run = "https://github.com/me/x/actions/runs/1"
	waiting := ghx.Plan{State: ghx.PlanWaiting}
	for _, name := range []string{"make", "nochecks", "refused"} {
		g.publish(t, behind(t, e, name), name)
	}
	for name, plans := range map[string][]ghx.Plan{
		"empty":         {waiting, waiting, {State: ghx.PlanEmpty, URL: run}},
		"empty-nocheck": {{State: ghx.PlanEmpty, URL: run}},
		"changes":       {waiting, {State: ghx.PlanChanges, URL: run}},
		"failed":        {{State: ghx.PlanFailed, URL: run}},
		"late":          {{State: ghx.PlanWaiting, URL: run}},
		"unreadable":    nil,
		"flaky":         {{State: ghx.PlanEmpty, URL: run}},
	} {
		settingsInstance(t, e, g, name, false)
		g.plans["me/"+name] = plans
	}
	settingsInstance(t, e, g, "number", true)
	for name := range e.hub.Instances {
		if !strings.Contains(name, "nocheck") {
			g.checks["me/"+name] = []string{"qa"}
		}
	}
	g.refuseAuto[pullURL("me/refused")] = true
	g.planErrors["me/flaky"] = 2

	o := e.prOpts(g)
	start := o.Now()
	_, pulls, failed := open(t, o)
	if len(failed) != 0 {
		t.Fatal(failed)
	}
	if body := g.pulls["me/empty"].Body; !strings.Contains(body, "`github/settings` 1 to 2") || !strings.Contains(body, "Terraform plan") {
		t.Errorf("description of a settings update = %q", body)
	}
	got := merge(t, o, pulls)
	if waited := o.Now().Sub(start); waited < 4*time.Minute || waited > 5*time.Minute {
		t.Errorf("waited %s in all, want at most five minutes", waited)
	}
	for name, want := range map[string]struct {
		merges      bool
		reason, url string
	}{
		"make":          {true, "", ""},
		"nochecks":      {false, "requires no checks", ""},
		"refused":       {false, "Auto merge is not allowed", ""},
		"empty":         {true, "", run},
		"empty-nocheck": {false, "requires no checks", run},
		"changes":       {false, "plan shows changes", run},
		"failed":        {false, "plan failed", run},
		"late":          {false, "plan has not finished", run},
		"flaky":         {true, "", run},
		"unreadable":    {false, "cannot be reached", ""},
		"number":        {true, "", ""},
	} {
		out, ok := got[name]
		if !ok || out.Merges != want.merges || !strings.Contains(out.Reason, want.reason) || out.PlanURL != want.url || (out.Merges && out.Reason != "") {
			t.Errorf("%s = %+v (%v), want %+v", name, out, ok, want)
		}
		commit, set := g.merged[pullURL("me/"+name)]
		if set != want.merges || (set && !strings.HasPrefix(git(t, filepath.Join(g.root, "me", name+".git"), "rev-parse", g.pulls["me/"+name].Head), commit)) {
			t.Errorf("%s: set to merge at %q", name, commit)
		}
	}
	if len(got) != 11 {
		t.Errorf("%d outcomes, want 11", len(got))
	}
}

func TestMerge_stops(t *testing.T) {
	e, g := settingsEnv(t), newGitHub(t)
	settingsInstance(t, e, g, "a", false)
	g.plans["me/a"] = []ghx.Plan{{State: ghx.PlanWaiting}}
	o := e.prOpts(g)
	_, pulls, _ := open(t, o)
	o.Sleep = func(context.Context, time.Duration) error { return context.Canceled }
	if err := update.Merge(context.Background(), o, pulls, func(update.Outcome) error { return nil }); !errors.Is(err, context.Canceled) {
		t.Errorf("error = %v", err)
	}
}

func TestPulls_conflictLeftOut(t *testing.T) {
	e, g := settingsEnv(t), newGitHub(t)
	e.version(t, 3, map[string]string{"go.mk": v3MK})
	e.version(t, 4, map[string]string{"go.mk": v4MK})
	yml := strings.Replace(settingsYML, "not_needed:\n  .: [make/go] # none here\n", "    make/go: { version: 3, path: mk/go.mk }\n", 1)
	g.publish(t, e.instance(t, "a", map[string]string{
		moduleMain: "mine\n", "infra/versions.tf": "v\n", workflow: "one\n", "mk/go.mk": v3MK, instance.FileName: yml,
	}, ""), "a")
	if _, _, failed := open(t, e.prOpts(g)); len(failed) != 0 {
		t.Fatal(failed)
	}
	updated, left, ok := strings.Cut(g.pulls["me/a"].Body, "Left out")
	if !ok || !strings.Contains(updated, "`make/go` 3 to 4") || !strings.Contains(left, "`github/settings` 1 to 2") || strings.Contains(left, "Terraform") {
		t.Errorf("description = %q", g.pulls["me/a"].Body)
	}
}
