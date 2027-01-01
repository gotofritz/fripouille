package forget_test

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/gotofritz/fripouille/internal/forget"
	"github.com/gotofritz/fripouille/internal/ghx"
	"github.com/gotofritz/fripouille/internal/gitx"
	"github.com/gotofritz/fripouille/internal/hub"
	"github.com/gotofritz/fripouille/internal/pulls"
	"github.com/gotofritz/fripouille/internal/store"
)

const yml = ".fripouille.yml"

// env is a store whose hub has docs and api, and the folder they are in.
type env struct {
	root, docs string
	store      *store.Store
}

func git(t *testing.T, dir string, args ...string) string {
	t.Helper()
	full := append([]string{"-c", "user.name=t", "-c", "user.email=t@example.com", "-c", "init.defaultBranch=main", "-C", dir}, args...)
	out, err := exec.Command("git", full...).CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return string(out)
}

func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func newEnv(t *testing.T) env {
	t.Helper()
	e := env{root: t.TempDir(), store: store.Open(filepath.Join(t.TempDir(), "store"), gitx.NewRunner())}
	e.docs = filepath.Join(e.root, "docs")
	h := hub.Hub{Instances: map[string]hub.Instance{}}
	for _, name := range []string{"docs", "api"} {
		dir := filepath.Join(e.root, name)
		write(t, filepath.Join(dir, yml), "components: {}\n")
		write(t, filepath.Join(dir, "README.md"), "# "+name+"\n")
		write(t, filepath.Join(dir, "mk", "common.mk"), "help:\n")
		git(t, dir, "init", "-q")
		git(t, dir, "add", ".")
		git(t, dir, "commit", "-q", "-m", "init")
		h.Instances[name] = hub.Instance{Path: dir}
	}
	if err := e.store.Create(context.Background(), h); err != nil {
		t.Fatal(err)
	}
	return e
}

func (e env) options(name string) forget.Options {
	return forget.Options{Cwd: e.root, Name: name, Git: gitx.NewRunner(), Store: e.store}
}

func (e env) hub(t *testing.T) hub.Hub {
	t.Helper()
	h, err := e.store.Hub()
	if err != nil {
		t.Fatal(err)
	}
	return h
}

func (e env) commits(t *testing.T) int {
	t.Helper()
	return strings.Count(git(t, e.store.Dir(), "log", "--oneline"), "\n")
}

// forgotten fails the test unless the hub has api only and ignores paths.
func (e env) forgotten(t *testing.T, paths ...string) {
	t.Helper()
	h := e.hub(t)
	if _, api := h.Instances["api"]; !api || len(h.Instances) != 1 {
		t.Errorf("instances = %v, want api only", h.Instances)
	}
	if !reflect.DeepEqual(append([]string{}, h.Ignored...), append([]string{}, paths...)) {
		t.Errorf("ignored = %v, want %v", h.Ignored, paths)
	}
}

// unchanged fails the test when the hub or docs is not as newEnv made it.
func (e env) unchanged(t *testing.T) {
	t.Helper()
	if h := e.hub(t); len(h.Instances) != 2 || len(h.Ignored) != 0 || e.commits(t) != 1 {
		t.Errorf("the hub changed: %+v", h)
	}
	if _, err := os.Stat(filepath.Join(e.docs, yml)); err != nil {
		t.Error(err)
	}
}

func run(t *testing.T, opts forget.Options) (forget.Plan, forget.Result, error) {
	t.Helper()
	p, err := forget.Make(context.Background(), opts)
	if err != nil {
		return p, forget.Result{}, err
	}
	r, err := forget.Apply(context.Background(), opts, p)
	return p, r, err
}

func TestForget_known(t *testing.T) {
	e := newEnv(t)
	p, r, err := run(t, e.options("docs"))
	if err != nil {
		t.Fatal(err)
	}
	if p.Name != "docs" || p.Dir != e.docs || p.Gone || !r.Deleted {
		t.Errorf("plan = %+v, result = %+v", p, r)
	}
	e.forgotten(t, e.docs)
	if n := e.commits(t); n != 2 {
		t.Errorf("the store has %d commits, want one more", n)
	}
	if s := strings.TrimSpace(git(t, e.docs, "status", "--porcelain")); s != "D "+yml {
		t.Errorf("status = %q, want only the deletion, not staged", s)
	}
}

func TestForget_whichRepository(t *testing.T) {
	for name, tt := range map[string]struct {
		cwd, name string
		prepare   func(t *testing.T, e env)
		want      string // in the error; "" when docs is forgotten
	}{
		"in a folder of it": {cwd: "docs/mk"},
		"in it, without its file": {cwd: "docs/mk", prepare: func(t *testing.T, e env) {
			git(t, e.docs, "rm", "-q", yml)
			git(t, e.docs, "commit", "-q", "-m", "rm")
		}},
		"not in the hub yet": {cwd: "docs", prepare: func(t *testing.T, e env) {
			h := e.hub(t)
			h.Forget(e.docs)
			if err := e.store.Commit(context.Background(), "x", h, nil); err != nil {
				t.Fatal(err)
			}
		}},
		"another one": {cwd: "api", name: "docs"},
		"in the root": {cwd: ".", want: "frip forget <name>"},
		"misspelt":    {cwd: "docs", name: "dosc", want: "api, docs"},
	} {
		t.Run(name, func(t *testing.T) {
			e := newEnv(t)
			if tt.prepare != nil {
				tt.prepare(t, e)
			}
			opts := e.options(tt.name)
			opts.Cwd = filepath.Join(e.root, tt.cwd)
			_, _, err := run(t, opts)
			if tt.want != "" {
				if err == nil || !strings.Contains(err.Error(), tt.want) || !strings.Contains(err.Error(), "api, docs") {
					t.Errorf("error = %v, want %q and the instances", err, tt.want)
				}
				e.unchanged(t)
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			e.forgotten(t, e.docs)
		})
	}
}

func TestForget_noInstances(t *testing.T) {
	e := newEnv(t)
	if err := e.store.Commit(context.Background(), "x", hub.Hub{}, nil); err != nil {
		t.Fatal(err)
	}
	if _, _, err := run(t, e.options("docs")); err == nil || !strings.Contains(err.Error(), "none") {
		t.Errorf("error = %v", err)
	}
}

func TestForget_unsavedFile(t *testing.T) {
	for name, change := range map[string]func(t *testing.T, e env){
		"changed": func(t *testing.T, e env) { write(t, filepath.Join(e.docs, yml), "components: {.: {}}\n") },
		"staged": func(t *testing.T, e env) {
			write(t, filepath.Join(e.docs, yml), "components: {.: {}}\n")
			git(t, e.docs, "add", ".")
		},
		"untracked": func(t *testing.T, e env) {
			git(t, e.docs, "rm", "-q", "--cached", yml)
			git(t, e.docs, "commit", "-q", "-m", "rm")
		},
		"ignored by git": func(t *testing.T, e env) {
			git(t, e.docs, "rm", "-q", "--cached", yml)
			write(t, filepath.Join(e.docs, ".gitignore"), yml+"\n")
			git(t, e.docs, "add", ".")
			git(t, e.docs, "commit", "-q", "-m", "rm")
		},
	} {
		t.Run(name, func(t *testing.T) {
			e := newEnv(t)
			change(t, e)
			if _, _, err := run(t, e.options("docs")); err == nil || !strings.Contains(err.Error(), yml) || !strings.Contains(err.Error(), "commit") {
				t.Errorf("error = %v, want one about the file", err)
			}
			e.unchanged(t)
		})
	}
}

func TestForget_otherWork(t *testing.T) {
	e := newEnv(t)
	write(t, filepath.Join(e.docs, "README.md"), "# changed\n")
	if _, _, err := run(t, e.options("docs")); err != nil {
		t.Fatal(err)
	}
	e.forgotten(t, e.docs)
	if s := git(t, e.docs, "status", "--porcelain"); !strings.Contains(s, "M README.md") {
		t.Errorf("status = %q", s)
	}
}

func TestForget_folderGone(t *testing.T) {
	for _, pr := range []bool{false, true} {
		e := newEnv(t)
		if err := os.RemoveAll(e.docs); err != nil {
			t.Fatal(err)
		}
		opts := e.options("docs")
		if pr {
			opts.Pulls = &pulls.Options{Git: opts.Git, GitHub: &github{signedOut: errors.New("not asked")}}
		}
		p, r, err := run(t, opts)
		if err != nil {
			t.Fatal(err)
		}
		if !p.Gone || r.Deleted || r.Pull.URL != "" {
			t.Errorf("plan = %+v, result = %+v", p, r)
		}
		e.forgotten(t)
	}
}

func TestForget_fileCannotBeDeleted(t *testing.T) {
	e := newEnv(t)
	opts := e.options("docs")
	p, err := forget.Make(context.Background(), opts)
	if err != nil {
		t.Fatal(err)
	}
	// A folder with something in it cannot be removed, on any system and by any
	// user, unlike a file in a read-only folder.
	if err := os.Remove(p.File); err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(p.File, "x"), "")
	if _, err := forget.Apply(context.Background(), opts, p); err == nil || !strings.Contains(err.Error(), "delete it yourself") {
		t.Errorf("error = %v", err)
	}
	e.forgotten(t, e.docs)
}

func TestForget_storeWithChanges(t *testing.T) {
	e := newEnv(t)
	write(t, filepath.Join(e.store.Dir(), "x"), "")
	if _, _, err := run(t, e.options("docs")); err == nil || !strings.Contains(err.Error(), "uncommitted changes") {
		t.Errorf("error = %v", err)
	}
	e.unchanged(t)
}

func TestForget_waiting(t *testing.T) {
	e := newEnv(t)
	h := e.hub(t)
	h.Instances["docs"] = hub.Instance{Path: e.docs, Pull: "https://github.com/me/docs/pull/1"}
	if err := e.store.Commit(context.Background(), "x", h, nil); err != nil {
		t.Fatal(err)
	}
	p, _, err := run(t, e.options("docs"))
	if err != nil || p.Waits != "https://github.com/me/docs/pull/1" {
		t.Errorf("plan = %+v, %v", p, err)
	}
}

// github is a GitHub whose main branches require a check.
type github struct {
	signedOut error
	open      []string
	refuse    bool
	pulls     []ghx.PullRequest
}

func (g *github) SignedIn(context.Context) error { return g.signedOut }

func (g *github) Repository(_ context.Context, repo string) (ghx.Repository, error) {
	return ghx.Repository{FullName: repo, DefaultBranch: "main"}, nil
}

func (g *github) OpenPulls(context.Context, string, ...string) ([]string, error) { return g.open, nil }

func (g *github) RequiredChecks(context.Context, string, string) ([]string, error) {
	return []string{"qa"}, nil
}

func (g *github) Plan(context.Context, string, string, string) (ghx.Plan, error) {
	return ghx.Plan{}, nil
}

func (g *github) OpenPullRequest(_ context.Context, _ string, pr ghx.PullRequest) (string, error) {
	if g.refuse {
		return "", errors.New("GitHub answered with HTTP 403")
	}
	g.pulls = append(g.pulls, pr)
	return "https://github.com/me/docs/pull/1", nil
}

func (g *github) MergeWhenReady(context.Context, string, string) error { return nil }

// onGitHub gives docs an origin, which is the bare repository it returns, and
// options to open a pull request there.
func (e env) onGitHub(t *testing.T, g *github) (forget.Options, string) {
	t.Helper()
	remote := t.TempDir()
	// git reaches git@github.com:<repo>.git through this instead of ssh: the
	// last argument is the command to run there.
	ssh := filepath.Join(t.TempDir(), "ssh")
	write(t, ssh, "#!/bin/sh\nfor c; do :; done\ncd '"+filepath.ToSlash(remote)+"' && exec sh -c \"$c\"\n")
	if err := os.Chmod(ssh, 0o700); err != nil { //nolint:gosec // a script to run
		t.Fatal(err)
	}
	t.Setenv("GIT_SSH", ssh)
	t.Setenv("GIT_SSH_VARIANT", "simple")
	bare := filepath.Join(remote, "me", "docs.git")
	git(t, e.root, "init", "-q", "--bare", bare)
	// Or a push starts a gc there that outlives the test.
	git(t, e.root, "-C", bare, "config", "receive.autogc", "false")
	git(t, e.docs, "remote", "add", "origin", "git@github.com:me/docs.git")
	git(t, e.docs, "push", "-q", "origin", "HEAD:main")
	opts := e.options("docs")
	opts.Pulls = &pulls.Options{Git: opts.Git, GitHub: g, Now: func() time.Time { return time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC) }}
	return opts, bare
}

func TestForgetPR(t *testing.T) {
	e, g := newEnv(t), &github{}
	opts, bare := e.onGitHub(t, g)
	// Work that GitHub does not have, on the file too, stays as it is.
	write(t, filepath.Join(e.docs, yml), "components: {.: {}}\n")
	before := git(t, e.docs, "status", "--porcelain", "--branch") + git(t, e.docs, "branch")
	p, r, err := run(t, opts)
	if err != nil {
		t.Fatal(err)
	}
	if p.Repo != "me/docs" || r.Pull.URL != "https://github.com/me/docs/pull/1" || r.Pull.LeaveOpen != "" || r.Deleted {
		t.Errorf("plan = %+v, result = %+v", p, r)
	}
	if got := strings.TrimSpace(git(t, bare, "diff", "--name-status", "main", "frip/forget-2027-01-01-1")); got != "D\t"+yml {
		t.Errorf("the pull request changes %q", got)
	}
	if after := git(t, e.docs, "status", "--porcelain", "--branch") + git(t, e.docs, "branch"); after != before {
		t.Errorf("the folder changed: %q, was %q", after, before)
	}
	if len(g.pulls) != 1 || !strings.HasPrefix(g.pulls[0].Title, "chore: ") || !strings.Contains(g.pulls[0].Body, yml) {
		t.Errorf("pull requests = %+v", g.pulls)
	}
	e.forgotten(t, e.docs)
}

func TestForgetPR_fileNotOnGitHub(t *testing.T) {
	e, g := newEnv(t), &github{}
	opts, _ := e.onGitHub(t, g)
	git(t, e.docs, "rm", "-q", yml)
	git(t, e.docs, "commit", "-q", "-m", "rm")
	git(t, e.docs, "push", "-q", "origin", "HEAD:main")
	p, r, err := run(t, opts)
	if err != nil || p.Repo != "" || r.Pull.URL != "" || len(g.pulls) != 0 {
		t.Errorf("plan = %+v, result = %+v, %v", p, r, err)
	}
	e.forgotten(t, e.docs)
}

func TestForgetPR_refused(t *testing.T) {
	for name, tt := range map[string]struct {
		g       *github
		prepare func(t *testing.T, e env, bare string)
		want    []string
	}{
		"signed out":          {g: &github{signedOut: errors.New("run gh auth login")}, want: []string{"gh auth login"}},
		"open from frip":      {g: &github{open: []string{"https://github.com/me/docs/pull/9"}}, want: []string{"pull/9", "close it"}},
		"pull request denied": {g: &github{refuse: true}, want: []string{"HTTP 403", "--pr"}},
		"not on GitHub": {g: &github{}, want: []string{"--pr"}, prepare: func(t *testing.T, e env, _ string) {
			git(t, e.docs, "remote", "remove", "origin")
		}},
		"archived": {g: &github{}, want: []string{"read-only", "frip forget docs", "without --pr"}, prepare: func(t *testing.T, _ env, bare string) {
			hook := filepath.Join(bare, "hooks", "pre-receive")
			write(t, hook, "#!/bin/sh\necho 'This repository was archived so it is read-only.' >&2\nexit 1\n")
			if err := os.Chmod(hook, 0o700); err != nil { //nolint:gosec // a hook to run
				t.Fatal(err)
			}
		}},
	} {
		t.Run(name, func(t *testing.T) {
			e := newEnv(t)
			opts, bare := e.onGitHub(t, tt.g)
			if tt.prepare != nil {
				tt.prepare(t, e, bare)
			}
			_, _, err := run(t, opts)
			for _, w := range tt.want {
				if err == nil || !strings.Contains(err.Error(), w) {
					t.Errorf("error = %v, want %q", err, w)
				}
			}
			e.unchanged(t)
		})
	}
}
