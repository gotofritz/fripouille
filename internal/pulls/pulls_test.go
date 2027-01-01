package pulls_test

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gotofritz/fripouille/internal/ghx"
	"github.com/gotofritz/fripouille/internal/gitx"
	"github.com/gotofritz/fripouille/internal/pulls"
)

func TestMain(m *testing.M) {
	for k, v := range map[string]string{"GIT_CONFIG_GLOBAL": os.DevNull, "GIT_CONFIG_NOSYSTEM": "1", "GIT_CONFIG_COUNT": "0"} {
		if err := os.Setenv(k, v); err != nil {
			panic(err)
		}
	}
	os.Exit(m.Run())
}

func git(t *testing.T, dir string, args ...string) string {
	t.Helper()
	full := append([]string{"-c", "user.name=t", "-c", "user.email=t@example.com", "-c", "init.defaultBranch=main", "-C", dir}, args...)
	out, err := exec.Command("git", full...).CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

// github answers from its fields, by "owner/name". Every main in checks
// requires one.
type github struct {
	open       []string
	checks     map[string]bool
	plans      map[string][]ghx.Plan // the last one stays
	planErrors map[string]int        // failures before the first answer
	refusePull bool
	pull       ghx.PullRequest
	merged     map[string]string // the commit, by address
}

func (g *github) SignedIn(context.Context) error { return nil }

// Repository knows me/old by its new name.
func (g *github) Repository(_ context.Context, repo string) (ghx.Repository, error) {
	return ghx.Repository{FullName: strings.Replace(repo, "me/old", "me/api", 1), DefaultBranch: "main"}, nil
}

func (g *github) OpenPulls(_ context.Context, _ string, prefixes ...string) ([]string, error) {
	if strings.Join(prefixes, " ") != "frip/update- frip/setup- frip/adopt- frip/discover- frip/forget-" {
		return nil, errors.New("wrong prefixes")
	}
	return g.open, nil
}

func (g *github) RequiredChecks(_ context.Context, repo, _ string) ([]string, error) {
	if g.checks[repo] {
		return []string{"qa"}, nil
	}
	return nil, nil
}

func (g *github) Plan(_ context.Context, repo, _, _ string) (ghx.Plan, error) {
	left := g.plans[repo]
	if g.planErrors[repo] > 0 || len(left) == 0 {
		g.planErrors[repo]--
		return ghx.Plan{}, errors.New("GitHub cannot be reached")
	}
	if len(left) > 1 {
		g.plans[repo] = left[1:]
	}
	return left[0], nil
}

func (g *github) OpenPullRequest(_ context.Context, repo string, pr ghx.PullRequest) (string, error) {
	if g.refusePull {
		return "", errors.New("GitHub answered with HTTP 422")
	}
	g.pull = pr
	return "https://github.com/" + repo + "/pull/1", nil
}

func (g *github) MergeWhenReady(_ context.Context, url, commit string) error {
	if strings.Contains(url, "refused") {
		return errors.New("GitHub refused: Auto merge is not allowed for this repository")
	}
	g.merged[url] = commit
	return nil
}

func newGitHub() *github {
	return &github{checks: map[string]bool{}, plans: map[string][]ghx.Plan{}, planErrors: map[string]int{}, merged: map[string]string{}}
}

// options have a clock that only waiting moves.
func options(g *github) pulls.Options {
	now := time.Date(2026, 12, 25, 9, 0, 0, 0, time.UTC)
	return pulls.Options{
		Git: gitx.NewRunner(), GitHub: g,
		Now:   func() time.Time { return now },
		Sleep: func(_ context.Context, d time.Duration) error { now = now.Add(d); return nil },
	}
}

// clone is a repository whose origin is me/old on a GitHub that git reaches
// in a folder: the bare repository returned second.
func clone(t *testing.T) (dir, bare string) {
	t.Helper()
	root := t.TempDir()
	dir, bare = filepath.Join(root, "api"), filepath.Join(root, "me", "old.git")
	ssh := filepath.Join(root, "ssh")
	// The last argument is the command to run on github.com.
	script := "#!/bin/sh\nfor c; do :; done\ncd '" + root + "' && exec sh -c \"$c\"\n"
	if err := os.WriteFile(ssh, []byte(script), 0o700); err != nil { //nolint:gosec // a script to run
		t.Fatal(err)
	}
	t.Setenv("GIT_SSH", ssh)
	t.Setenv("GIT_SSH_VARIANT", "simple")
	git(t, root, "init", "-q", "--bare", bare)
	// Or a push starts a gc there that outlives the test.
	git(t, root, "-C", bare, "config", "receive.autogc", "false")
	git(t, root, "init", "-q", dir)
	git(t, dir, "commit", "-q", "--allow-empty", "-m", "init")
	git(t, dir, "remote", "add", "origin", "git@github.com:me/old.git")
	git(t, dir, "push", "-q", "origin", "HEAD:main")
	return dir, bare
}

func TestFindAndOpen(t *testing.T) {
	ctx, g := context.Background(), newGitHub()
	opts := options(g)
	dir, bare := clone(t)
	start, err := pulls.Find(ctx, opts, dir)
	if want := (pulls.Start{Repo: "me/api", Base: "main", Head: git(t, bare, "rev-parse", "main")}); err != nil || start != want {
		t.Fatalf("Find() = %+v, %v; want %+v", start, err, want)
	}
	git(t, dir, "push", "-q", "origin", "HEAD:refs/heads/frip/setup-make-2026-12-25-1")
	c := pulls.Change{Start: start, Name: "api", Dir: dir, Files: map[string][]byte{"a": []byte("1\n")}, Branch: "frip/setup-make-", Title: "chore: a", Body: "why", LeaveOpen: "look"}
	pull, err := pulls.Open(ctx, opts, c)
	if err != nil {
		t.Fatal(err)
	}
	const branch = "frip/setup-make-2026-12-25-2"
	if want := (ghx.PullRequest{Head: branch, Base: "main", Title: "chore: a", Body: "why"}); g.pull != want {
		t.Errorf("pull request = %+v, want %+v", g.pull, want)
	}
	if want := (pulls.Pull{Name: "api", Repo: "me/api", Base: "main", LeaveOpen: "look", Commit: git(t, bare, "rev-parse", branch), URL: "https://github.com/me/api/pull/1"}); pull != want {
		t.Errorf("Open() = %+v, want %+v", pull, want)
	}
	if got := git(t, bare, "diff", "--name-only", "main", branch); got != "a" {
		t.Errorf("the branch changes %q", got)
	}

	g.refusePull = true
	if _, err := pulls.Open(ctx, opts, c); err == nil || !strings.Contains(err.Error(), "https://github.com/me/api/compare/main...frip/setup-make-2026-12-25-3?expand=1") {
		t.Errorf("without a pull request: error = %v", err)
	}
	g.open = []string{"u"}
	if start, err := pulls.Find(ctx, opts, dir); err != nil || start.Open != "u" || start.Head != "" {
		t.Errorf("with one open: %+v, %v", start, err)
	}
	git(t, dir, "remote", "remove", "origin")
	if _, err := pulls.Find(ctx, opts, dir); !errors.Is(err, pulls.ErrNoOrigin) {
		t.Errorf("without an origin: %v", err)
	}
}

func TestMerge(t *testing.T) {
	const run = "https://github.com/me/x/actions/runs/1"
	waiting := ghx.Plan{State: ghx.PlanWaiting}
	g := newGitHub()
	g.planErrors["me/flaky"] = 2
	var opened []pulls.Pull
	tests := []struct {
		name, leave string
		plans       []ghx.Plan // of one that changes settings
		merges      bool
		reason, url string
	}{
		{"files", "", nil, true, "", ""},
		{"nochecks", "", nil, false, "requires no checks", ""},
		{"refused", "", nil, false, "Auto merge is not allowed", ""},
		{"left", "look at it", nil, false, "look at it", ""},
		{"empty", "", []ghx.Plan{waiting, waiting, {State: ghx.PlanEmpty, URL: run}}, true, "", run},
		{"empty-nochecks", "", []ghx.Plan{{State: ghx.PlanEmpty, URL: run}}, false, "requires no checks", run},
		{"changes", "", []ghx.Plan{waiting, {State: ghx.PlanChanges, URL: run}}, false, "plan shows changes", run},
		{"failed", "", []ghx.Plan{{State: ghx.PlanFailed, URL: run}}, false, "plan failed", run},
		{"late", "", []ghx.Plan{{State: ghx.PlanWaiting, URL: run}}, false, "plan has not finished", run},
		{"flaky", "", []ghx.Plan{{State: ghx.PlanEmpty, URL: run}}, true, "", run},
		{"unreadable", "", []ghx.Plan{}, false, "cannot be reached", ""},
	}
	for _, tt := range tests {
		p := pulls.Pull{Name: tt.name, Repo: "me/" + tt.name, Base: "main", Commit: "c-" + tt.name, URL: "u-" + tt.name, LeaveOpen: tt.leave}
		if tt.plans != nil {
			p.Workflow = "terraform.yml"
			g.plans[p.Repo] = tt.plans
		}
		g.checks[p.Repo] = !strings.HasSuffix(tt.name, "nochecks")
		opened = append(opened, p)
	}
	opts := options(g)
	start, got := opts.Now(), map[string]pulls.Outcome{}
	if err := pulls.Merge(context.Background(), opts, opened, func(o pulls.Outcome) error { got[o.Pull.Name] = o; return nil }); err != nil {
		t.Fatal(err)
	}
	if waited := opts.Now().Sub(start); waited < 4*time.Minute || waited > 5*time.Minute {
		t.Errorf("waited %s in all, want at most five minutes", waited)
	}
	for _, tt := range tests {
		out := got[tt.name]
		if out.Merges != tt.merges || !strings.Contains(out.Reason, tt.reason) || (tt.reason == "") != (out.Reason == "") || out.PlanURL != tt.url {
			t.Errorf("%s = %+v, want %+v", tt.name, out, tt)
		}
		want := ""
		if tt.merges {
			want = "c-" + tt.name
		}
		if g.merged["u-"+tt.name] != want {
			t.Errorf("%s: set to merge at %q, want %q", tt.name, g.merged["u-"+tt.name], want)
		}
	}
}

func TestMerge_stops(t *testing.T) {
	g := newGitHub()
	g.plans["me/a"] = []ghx.Plan{{State: ghx.PlanWaiting}}
	opts := options(g)
	opts.Sleep = func(context.Context, time.Duration) error { return context.Canceled }
	err := pulls.Merge(context.Background(), opts, []pulls.Pull{{Repo: "me/a", Workflow: "terraform.yml"}}, func(pulls.Outcome) error { return nil })
	if !errors.Is(err, context.Canceled) {
		t.Errorf("error = %v", err)
	}
}

func TestSubject(t *testing.T) {
	const short = "chore: frip update 3 units"
	for name, tt := range map[string]struct {
		long  string
		names bool
	}{
		"72 characters":             {strings.Repeat("x", 72), true},
		"73 characters":             {strings.Repeat("x", 73), false},
		"72 characters, more bytes": {strings.Repeat("é", 72), true},
	} {
		t.Run(name, func(t *testing.T) {
			want := short
			if tt.names {
				want = tt.long
			}
			if got := pulls.Subject(tt.long, short); got != want {
				t.Errorf("Subject = %q, want %q", got, want)
			}
		})
	}
}

func TestCount(t *testing.T) {
	if got := pulls.Count(1, "unit") + ", " + pulls.Count(7, "unit"); got != "1 unit, 7 units" {
		t.Errorf("Count = %q", got)
	}
}
