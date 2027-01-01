package cli

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gotofritz/fripouille/internal/ghx"
	"github.com/gotofritz/fripouille/internal/gitx"
	"github.com/gotofritz/fripouille/internal/hub"
	"github.com/gotofritz/fripouille/internal/pulls"
	"github.com/gotofritz/fripouille/internal/store"
)

// fakePulls is a GitHub on which every main requires a check, but for the
// repositories in unchecked.
type fakePulls struct {
	signedOut  error
	open       []string
	openIn     map[string][]string
	requests   []ghx.PullRequest
	unchecked  map[string]bool
	refusePull map[string]bool
	opened     []string
	merged     []string
	plans      map[string]ghx.Plan
}

func (g *fakePulls) SignedIn(context.Context) error { return g.signedOut }

func (g *fakePulls) Repository(_ context.Context, repo string) (ghx.Repository, error) {
	return ghx.Repository{FullName: repo, DefaultBranch: "main"}, nil
}

func (g *fakePulls) OpenPulls(_ context.Context, repo string, _ ...string) ([]string, error) {
	return append(g.openIn[repo], g.open...), nil
}

func (g *fakePulls) RequiredChecks(_ context.Context, repo, _ string) ([]string, error) {
	if g.unchecked[repo] {
		return nil, nil
	}
	return []string{"CI passed"}, nil
}

func (g *fakePulls) Plan(_ context.Context, repo, _, _ string) (ghx.Plan, error) {
	if p, ok := g.plans[repo]; ok {
		return p, nil
	}
	return ghx.Plan{}, errors.New("no settings here")
}

func (g *fakePulls) OpenPullRequest(_ context.Context, repo string, pr ghx.PullRequest) (string, error) {
	if g.refusePull[repo] {
		return "", errors.New("GitHub answered with HTTP 422")
	}
	g.opened = append(g.opened, repo)
	g.requests = append(g.requests, pr)
	return "https://github.com/" + repo + "/pull/7", nil
}

func (g *fakePulls) MergeWhenReady(_ context.Context, url, _ string) error {
	g.merged = append(g.merged, url)
	return nil
}

// fakeSSH makes git find the repositories of github.com in the folder root.
func fakeSSH(t *testing.T, root string) {
	t.Helper()
	ssh := filepath.Join(t.TempDir(), "ssh")
	// The last argument is the command to run on github.com.
	script := "#!/bin/sh\nfor c; do :; done\ncd '" + root + "' && exec sh -c \"$c\"\n"
	if err := os.WriteFile(ssh, []byte(script), 0o700); err != nil { //nolint:gosec // a script to run
		t.Fatal(err)
	}
	t.Setenv("GIT_SSH", ssh)
	t.Setenv("GIT_SSH_VARIANT", "simple")
}

// newPullsEnv is newUpdateEnv with a second instance, b, like a, both with
// an origin on GitHub, which git finds in a folder.
func newPullsEnv(t *testing.T) updateEnv {
	t.Helper()
	e := newUpdateEnv(t)
	root := t.TempDir()
	fakeSSH(t, root)

	b := filepath.Join(e.cwd, "b")
	gitT(t, e.cwd, "clone", "-q", e.inst, b)
	gitT(t, b, "remote", "remove", "origin")
	for name, dir := range map[string]string{"a": e.inst, "b": b} {
		gitT(t, root, "init", "-q", "--bare", "me/"+name+".git")
		// Or a push starts a gc there that outlives the test.
		gitT(t, root, "-C", "me/"+name+".git", "config", "receive.autogc", "false")
		gitT(t, dir, "remote", "add", "origin", "git@github.com:me/"+name+".git")
		gitT(t, dir, "push", "-q", "origin", "HEAD:main")
	}
	s := store.Open(e.defaultStore(), gitx.NewRunner())
	h, err := s.Hub()
	if err != nil {
		t.Fatal(err)
	}
	h.Instances["b"] = hub.Instance{Path: b}
	if err := s.Commit(context.Background(), "b", h, nil); err != nil {
		t.Fatal(err)
	}
	return e
}

func TestUpdatePR_agreeingOnce(t *testing.T) {
	e, c := newPullsEnv(t), &confirmAnswers{answer: true}
	g := &fakePulls{unchecked: map[string]bool{"me/b": true}}
	out, err := e.runWith(t, g, c, e.cwd, "--pr")
	if err != nil {
		t.Fatal(err)
	}
	if len(c.asked) != 1 || !strings.Contains(c.asked[0], "me/a, me/b") || !strings.Contains(c.asked[0], "merge") {
		t.Errorf("asked %q, want one question naming both", c.asked)
	}
	wantLines(t, out,
		"a: opened https://github.com/me/a/pull/7\n    ✅ merges when its checks pass\n"+
			"b: opened https://github.com/me/b/pull/7\n    left open: main requires no checks, so it is for you to merge\n")
	if len(g.opened) != 2 || len(g.merged) != 1 || e.branches(t) != "" {
		t.Errorf("opened %v, merged %v, local branches %q", g.opened, g.merged, e.branches(t))
	}
}

// Plans take minutes, so they are waited for together.
func TestPullReport_plans(t *testing.T) {
	g := &fakePulls{plans: map[string]ghx.Plan{
		"me/a": {State: ghx.PlanEmpty}, "me/b": {State: ghx.PlanChanges, URL: "https://github.com/me/b/actions/runs/1"},
	}}
	var out bytes.Buffer
	r := pullReport{out: &out, opts: pulls.Options{GitHub: g, Now: time.Now, Sleep: sleep}}
	for _, p := range []pulls.Pull{
		{Name: "a", Repo: "me/a", Base: "main", Workflow: "terraform.yml"},
		{Name: "b", Repo: "me/b", Base: "main", Workflow: "terraform.yml"},
		{Name: "c", Repo: "me/c", Base: "main"},
		{Name: "d", Repo: "me/d", Base: "main", Workflow: "terraform.yml", LeaveOpen: "it conflicts"},
	} {
		out.WriteString(p.Name + "\n")
		if err := r.opened(context.Background(), p); err != nil {
			t.Fatal(err)
		}
	}
	if err := r.finish(context.Background()); err != nil {
		t.Fatal(err)
	}
	want := `a
    waits for its Terraform plan
b
    waits for its Terraform plan
c
    ✅ merges when its checks pass
d
    left open: it conflicts
waiting for the Terraform plans, for up to five minutes
a: ✅ merges when its checks pass
b: left open: its Terraform plan shows changes, so read it first
    plan: https://github.com/me/b/actions/runs/1
`
	if out.String() != want {
		t.Errorf("got:\n%s\nwant:\n%s", out.String(), want)
	}
}

func TestUpdatePR_nothingPushed(t *testing.T) {
	for name, tt := range map[string]struct {
		g    *fakePulls
		c    *confirmAnswers
		args []string
		want []string
		err  string
	}{
		"declined":   {g: &fakePulls{}, c: &confirmAnswers{}, want: []string{"make/go 1 -> 2"}},
		"piped":      {g: &fakePulls{}, want: []string{"make/go 1 -> 2", "plan only"}},
		"open":       {g: &fakePulls{open: []string{"https://github.com/me/a/pull/3"}}, args: []string{"--yes"}, want: []string{"a: skipped, a pull request from frip is still open: https://github.com/me/a/pull/3"}},
		"signed out": {g: &fakePulls{signedOut: errors.New("run gh auth login")}, args: []string{"--yes"}, err: "gh auth login"},
	} {
		t.Run(name, func(t *testing.T) {
			e := newPullsEnv(t)
			out, err := e.runWith(t, tt.g, tt.c, e.cwd, append(tt.args, "--pr")...)
			if (err == nil) != (tt.err == "") || (err != nil && !strings.Contains(err.Error(), tt.err)) {
				t.Errorf("error = %v, want %q", err, tt.err)
			}
			wantLines(t, out, tt.want...)
			if len(tt.g.opened) != 0 || strings.Contains(gitT(t, e.inst, "ls-remote", "origin"), "frip/") {
				t.Error("something was pushed")
			}
		})
	}
}

func TestUpdatePR_failures(t *testing.T) {
	e := newPullsEnv(t)
	gitT(t, e.inst, "remote", "set-url", "origin", "git@github.com:me/gone.git")
	g := &fakePulls{}
	out, err := e.runWith(t, g, nil, e.cwd, "--pr", "--yes")
	if err == nil || !strings.Contains(err.Error(), "a") {
		t.Errorf("error = %v, want one naming a", err)
	}
	wantLines(t, out, "a: failed: ", "b: opened https://github.com/me/b/pull/7\n    ✅ merges when")

	e = newPullsEnv(t)
	g = &fakePulls{refusePull: map[string]bool{"me/a": true}}
	out, err = e.runWith(t, g, nil, e.cwd, "--pr", "--yes")
	if err == nil {
		t.Error("no error")
	}
	wantLines(t, out, "a: failed: pushed frip/update-2026-12-25-1", "https://github.com/me/a/compare/main...frip/update-2026-12-25-1", "b: opened ")
}

func TestUpdatePR_noGitHubOrigin(t *testing.T) {
	e := newPullsEnv(t)
	gitT(t, e.inst, "remote", "remove", "origin")
	out, err := e.runWith(t, &fakePulls{}, nil, e.cwd, "--pr", "--yes")
	if err != nil {
		t.Error(err)
	}
	wantLines(t, out, "warning: skipping a", "b: opened ")
}

func TestSleep(t *testing.T) {
	if err := sleep(context.Background(), time.Millisecond); err != nil {
		t.Error(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := sleep(ctx, time.Hour); !errors.Is(err, context.Canceled) {
		t.Errorf("error = %v", err)
	}
}
