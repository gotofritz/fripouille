package add_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gotofritz/fripouille/internal/add"
	"github.com/gotofritz/fripouille/internal/ghx"
	"github.com/gotofritz/fripouille/internal/gitx"
	"github.com/gotofritz/fripouille/internal/hub"
	"github.com/gotofritz/fripouille/internal/pulls"
	"github.com/gotofritz/fripouille/internal/update"
)

// What the plans say is tested through frip update, which is what makes them.

// branch is the one that frip update makes in these tests.
const branch = "frip/update-2026-12-25-1"

// planned is the plan for one repository, and the options it was made with.
type planned struct {
	opts update.Options
	update.InstancePlan
}

func (e *env) options(t *testing.T, strandName, cwd string) update.Options {
	t.Helper()
	return update.Options{
		Scope: add.Scope{Strand: strandNamed(t, strandName)}, Cwd: cwd, Root: e.root, Config: e.cfg, Git: gitx.NewRunner(), Store: e.store,
		Now: func() time.Time { return time.Date(2026, 12, 25, 22, 0, 0, 0, time.UTC) },
	}
}

func plan(t *testing.T, opts update.Options) planned {
	t.Helper()
	p, err := update.Make(context.Background(), opts)
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Instances) != 1 || p.Instances[0].Err != nil {
		t.Fatalf("plans = %+v, want one", p.Instances)
	}
	return planned{opts, p.Instances[0]}
}

// without is p with everything it adds recorded as not needed.
func (p planned) without(t *testing.T) planned {
	t.Helper()
	w, err := update.Without(context.Background(), p.opts, p.InstancePlan, append(p.Added.Units, p.Added.Documents...))
	if err != nil {
		t.Fatal(err)
	}
	return planned{p.opts, w}
}

// apply makes p's branch.
func apply(t *testing.T, p planned) {
	t.Helper()
	got, err := update.Apply(context.Background(), p.opts, p.InstancePlan)
	if err != nil || got.Branch != branch {
		t.Fatalf("branch = %+v, error = %v", got, err)
	}
}

// open opens p's pull request.
func open(t *testing.T, p planned) pulls.Pull {
	t.Helper()
	pull, err := update.Open(context.Background(), p.opts, p.InstancePlan)
	if err != nil {
		t.Fatal(err)
	}
	return pull
}

// describe is what the user reads of the units that p adds, "" when it has
// nothing to say.
func describe(p planned) string {
	var b strings.Builder
	a := p.Added
	say := func(words string, names []string) {
		if len(names) > 0 {
			fmt.Fprintln(&b, words, add.And(names))
		}
	}
	if len(a.Units) > 0 {
		fmt.Fprintf(&b, "add %s on the new branch\n", add.InWords(a.Units))
	}
	say("with a first", a.First)
	say("putting a block in", a.Blocks)
	say("replacing", a.Replaced)
	say("removing", a.Removed)
	for _, r := range a.Again {
		say("working out again", []string{r.Key})
	}
	for _, m := range a.Leave {
		fmt.Fprintln(&b, m.Title+"\n"+m.Text)
	}
	for _, n := range append(a.Notes, p.Warnings...) {
		fmt.Fprintln(&b, n)
	}
	return b.String()
}

// github is a GitHub whose pull requests are kept, by "owner/name".
type github struct {
	pulls map[string]ghx.PullRequest
}

func (*github) SignedIn(context.Context) error { return nil }

func (*github) Repository(_ context.Context, repo string) (ghx.Repository, error) {
	return ghx.Repository{FullName: repo, DefaultBranch: "main"}, nil
}

func (*github) OpenPulls(context.Context, string, ...string) ([]string, error) { return nil, nil }

func (*github) RequiredChecks(context.Context, string, string) ([]string, error) {
	return []string{"qa"}, nil
}

func (*github) Plan(context.Context, string, string, string) (ghx.Plan, error) {
	return ghx.Plan{}, nil
}

func (g *github) OpenPullRequest(_ context.Context, repo string, pr ghx.PullRequest) (string, error) {
	g.pulls[repo] = pr
	return "https://github.com/" + repo + "/pull/1", nil
}

func (*github) MergeWhenReady(context.Context, string, string) error { return nil }

func (*github) Variables(context.Context, string) ([]string, error) { return nil, nil }

func (*github) Secrets(context.Context, string) ([]string, error) { return nil, nil }

func (*github) LastPushRun(context.Context, string, string) (*ghx.Run, error) { return nil, nil }

func (*github) LatestCommit(context.Context, string, string) (string, error) {
	return "", errors.New("not asked in these tests")
}

// online is an env whose repositories are on a GitHub that git reaches in
// the folder remotes.
type online struct {
	*env
	gh      *github
	remotes string
}

func newOnline(t *testing.T) *online {
	t.Helper()
	o := &online{env: newEnv(t), gh: &github{pulls: map[string]ghx.PullRequest{}}, remotes: t.TempDir()}
	ssh := filepath.Join(t.TempDir(), "ssh")
	// The last argument is the command to run on github.com.
	script := "#!/bin/sh\nfor c; do :; done\ncd '" + o.remotes + "' && exec sh -c \"$c\"\n"
	if err := os.WriteFile(ssh, []byte(script), 0o700); err != nil { //nolint:gosec // a script to run
		t.Fatal(err)
	}
	t.Setenv("GIT_SSH", ssh)
	t.Setenv("GIT_SSH_VARIANT", "simple")
	return o
}

// repo makes an instance that the hub knows, pushed to me/<name>.
func (o *online) repo(t *testing.T, name string, files map[string]string) string {
	t.Helper()
	dir := o.env.repo(t, name, files)
	bare := filepath.Join("me", name+".git")
	git(t, o.remotes, "init", "-q", "--bare", bare)
	git(t, filepath.Join(o.remotes, bare), "config", "receive.autogc", "false")
	git(t, dir, "remote", "add", "origin", "git@github.com:me/"+name+".git")
	git(t, dir, "push", "-q", "origin", "HEAD:main")
	o.hub.Instances[name] = hub.Instance{Path: dir}
	if err := o.store.Commit(context.Background(), name, o.hub, nil); err != nil {
		t.Fatal(err)
	}
	return dir
}

func (o *online) options(t *testing.T, strandName, cwd string) update.Options {
	t.Helper()
	opts := o.env.options(t, strandName, cwd)
	opts.Pulls = &pulls.Options{Git: opts.Git, GitHub: o.gh, Now: opts.Now, Sleep: func(context.Context, time.Duration) error { return nil }}
	return opts
}

// all plans every repository, by its name on GitHub.
func all(t *testing.T, opts update.Options) map[string]planned {
	t.Helper()
	opts.All = true
	p, err := update.Make(context.Background(), opts)
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]planned{}
	for _, ip := range p.Instances {
		if ip.Err != nil {
			t.Errorf("%s: %v", ip.Name, ip.Err)
		}
		out[ip.Repo] = planned{opts, ip}
	}
	return out
}

// show is the file at p on the branch of me/<name>'s pull request.
func (o *online) show(t *testing.T, name, p string) string {
	t.Helper()
	return git(t, filepath.Join(o.remotes, "me", name+".git"), "show", o.gh.pulls["me/"+name].Head+":"+p)
}
