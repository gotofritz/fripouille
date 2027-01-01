package adopt_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/gotofritz/fripouille/internal/adopt"
	"github.com/gotofritz/fripouille/internal/fingerprint"
	"github.com/gotofritz/fripouille/internal/ghx"
	"github.com/gotofritz/fripouille/internal/gitx"
	"github.com/gotofritz/fripouille/internal/instance"
	"github.com/gotofritz/fripouille/internal/pulls"
)

// github is a GitHub whose repositories are bare ones in a folder.
type github struct {
	root       string
	signedOut  error
	open       []string
	refusePull bool
	pulls      []ghx.PullRequest
}

func (g *github) SignedIn(context.Context) error { return g.signedOut }

func (g *github) Repository(_ context.Context, repo string) (ghx.Repository, error) {
	return ghx.Repository{FullName: repo, DefaultBranch: "main"}, nil
}

func (g *github) OpenPulls(context.Context, string, ...string) ([]string, error) { return g.open, nil }

func (g *github) RequiredChecks(context.Context, string, string) ([]string, error) { return nil, nil }

func (g *github) Plan(context.Context, string, string, string) (ghx.Plan, error) {
	return ghx.Plan{}, nil
}

func (g *github) OpenPullRequest(_ context.Context, _ string, pr ghx.PullRequest) (string, error) {
	if g.refusePull {
		return "", errors.New("GitHub answered with HTTP 422")
	}
	g.pulls = append(g.pulls, pr)
	return "https://github.com/me/api/pull/1", nil
}

func (g *github) MergeWhenReady(context.Context, string, string) error { return nil }

func newGitHub(t *testing.T) *github {
	t.Helper()
	g := &github{root: t.TempDir()}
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

func (g *github) bare() string { return filepath.Join(g.root, "me", "api.git") }

// publish gives the repository at dir the origin me/api on g.
func (g *github) publish(t *testing.T, dir string) {
	t.Helper()
	write(t, filepath.Join(g.root, "me", "x"), "")
	git(t, g.root, "init", "-q", "--bare", g.bare())
	// Or a push starts a gc there that outlives the test.
	git(t, g.root, "-C", g.bare(), "config", "receive.autogc", "false")
	git(t, dir, "remote", "add", "origin", "git@github.com:me/api.git")
	push(t, dir)
}

func push(t *testing.T, dir string) {
	t.Helper()
	git(t, dir, "push", "-q", "origin", "HEAD:main")
}

func (g *github) branches(t *testing.T) string {
	t.Helper()
	return git(t, g.bare(), "branch", "--list", "--format=%(refname:short)", "frip/*")
}

func (e env) prOptions(g *github, cwd string, keys ...string) adopt.Options {
	var refs []adopt.Ref
	for _, k := range keys {
		refs = append(refs, ref(k))
	}
	o := e.options(cwd, "", refs...)
	o.Pulls = &pulls.Options{Git: gitx.NewRunner(), GitHub: g, Now: func() time.Time { return time.Date(2026, 12, 26, 12, 0, 0, 0, time.UTC) }}
	return o
}

// published is a store, and an instance called api whose main is on g.
func published(t *testing.T) (env, *github, string) {
	t.Helper()
	e, g := newEnv(t), newGitHub(t)
	dir := filepath.Join(e.root, "api")
	write(t, filepath.Join(dir, auditGo), "name: Audit\n")
	goCLI(t, dir)
	g.publish(t, dir)
	return e, g, dir
}

func openPull(t *testing.T, o adopt.Options) (adopt.Plan, pulls.Pull) {
	t.Helper()
	p, err := adopt.Make(context.Background(), o)
	if err != nil {
		t.Fatal(err)
	}
	pull, err := adopt.Open(context.Background(), o, p)
	if err != nil {
		t.Fatal(err)
	}
	return p, pull
}

// recorded is the instance file on the branch frip pushed.
func (g *github) recorded(t *testing.T, branch string) instance.File {
	t.Helper()
	f, _ := instance.Parse([]byte(git(t, g.bare(), "show", branch+":.fripouille.yml")))
	return f
}

const branch1 = "frip/adopt-2026-12-26-1"

func TestPull(t *testing.T) {
	e, g, dir := published(t)
	head := git(t, dir, "rev-parse", "--short", "HEAD")
	// Work in progress, away from main.
	git(t, dir, "switch", "-q", "-c", "work")
	write(t, filepath.Join(dir, "main.go"), "package main // committed\n")
	git(t, dir, "commit", "-q", "-am", "work")
	write(t, filepath.Join(dir, "main.go"), "package main // edited\n")
	before := git(t, dir, "for-each-ref", "refs/heads") + git(t, dir, "status", "--porcelain")

	p, pull := openPull(t, e.prOptions(g, dir, unitGo, "github/audit-go"))
	if p.Repo != "me/api" || len(p.Units) != 2 || pull.URL == "" || pull.Workflow != "" || pull.LeaveOpen != "" {
		t.Errorf("plan %+v, pull %+v", p, pull)
	}
	if after := git(t, dir, "for-each-ref", "refs/heads") + git(t, dir, "status", "--porcelain"); after != before {
		t.Errorf("the local copy changed:\n%s\nwas\n%s", after, before)
	}
	h, _ := e.store.Hub()
	if v := h.Units[unitGo].Versions[1]; v.Commit != head || v.Fingerprint != fingerprint.OfFiles(unit(goMK)) {
		t.Errorf("version 1 = %+v, want main's commit %s", v, head)
	}
	if got := git(t, g.bare(), "diff", "--name-only", "main", branch1); got != ".fripouille.yml" {
		t.Errorf("the pull request changes %q", got)
	}
	f := g.recorded(t, branch1).Synced["."]
	if f[unitGo].Version != 1 || f["github/audit-go"].Version != 1 {
		t.Errorf("recorded %+v", f)
	}
	if len(g.pulls) != 1 {
		t.Fatalf("pull requests: %+v", g.pulls)
	}
	pr := g.pulls[0]
	if pr.Title != "chore: frip adopt make/go v1, github/audit-go v1" || pr.Base != "main" || pr.Head != branch1 {
		t.Errorf("pull request %+v", pr)
	}
	for _, want := range []string{"`make/go` version 1", "`github/audit-go` version 1"} {
		if !strings.Contains(pr.Body, want) {
			t.Errorf("description lacks %q:\n%s", want, pr.Body)
		}
	}
}

// Merging the pull request of the settings unit changes no settings.
func TestPull_settings(t *testing.T) {
	e, g := newEnv(t), newGitHub(t)
	dir := filepath.Join(e.root, "api")
	withSettings(t, dir)
	g.publish(t, dir)
	_, pull := openPull(t, e.prOptions(g, filepath.Join(dir, "infra"), unitSettings))
	if pull.Workflow != "" || git(t, g.bare(), "diff", "--name-only", "main", branch1) != ".fripouille.yml" {
		t.Errorf("pull = %+v", pull)
	}
	if f := g.recorded(t, branch1); f.Synced["."][unitSettings].Version != 1 || len(f.NotNeeded) != 1 {
		t.Errorf("recorded %+v", f)
	}
}

func TestPull_component(t *testing.T) {
	e, g := newEnv(t), newGitHub(t)
	dir := filepath.Join(e.root, "api")
	ext := filepath.Join(dir, "extension")
	write(t, filepath.Join(ext, "package.json"), "{}")
	write(t, filepath.Join(ext, "tsconfig.json"), "{}")
	write(t, filepath.Join(ext, "mk", "typescript.mk"), "test:\n\tpnpm test\n")
	goCLI(t, dir)
	g.publish(t, dir)
	openPull(t, e.prOptions(g, ext, "make/typescript"))
	if got := g.recorded(t, branch1).Synced["extension"]["make/typescript"]; got.Version != 1 || got.Path != "extension/mk/typescript.mk" {
		t.Errorf("recorded %+v", got)
	}
	if g.pulls[0].Title != "chore: frip adopt make/typescript v1 from extension" {
		t.Errorf("title = %q", g.pulls[0].Title)
	}
}

func TestPull_nextVersion(t *testing.T) {
	e, g, dir := published(t)
	seed(t, e, 2, "test:\n\techo v2\n")
	if err := instance.SetSynced(dir, ".", unitGo, instance.Synced{Version: 2, Path: pathGo}); err != nil {
		t.Fatal(err)
	}
	git(t, dir, "commit", "-q", "-am", "synced")
	push(t, dir)
	p, _ := openPull(t, e.prOptions(g, dir, unitGo))
	u := p.Units[0]
	if u.Version != 3 || string(u.Old[pathGo]) != "test:\n\techo v2\n" || string(u.New[pathGo]) != goMK || string(u.New[pathCover]) != coverage {
		t.Errorf("unit = %+v", u)
	}
}

// The version is there, from a push that failed or another repository.
func TestPull_onlyRecords(t *testing.T) {
	e, g, dir := published(t)
	seed(t, e, 2, goMK)
	before := git(t, e.store.Dir(), "rev-parse", "HEAD")
	p, _ := openPull(t, e.prOptions(g, dir, unitGo))
	if p.Units[0].Created || p.Units[0].Version != 2 || g.recorded(t, branch1).Synced["."][unitGo].Version != 2 {
		t.Errorf("plan = %+v", p)
	}
	if git(t, e.store.Dir(), "rev-parse", "HEAD") != before {
		t.Error("the store changed")
	}
	// Once merged, there is nothing left.
	git(t, g.bare(), "update-ref", "refs/heads/main", branch1)
	p, err := adopt.Make(context.Background(), e.prOptions(g, dir, unitGo))
	if err != nil || len(p.Files) != 0 {
		t.Errorf("after the merge: %+v, %v; want nothing to record", p.Files, err)
	}
}

func TestPull_refusals(t *testing.T) {
	tests := []struct {
		name   string
		change func(t *testing.T, e env, g *github, dir string)
		key    string
		want   []string
	}{
		{name: "edit not pushed", change: func(t *testing.T, _ env, _ *github, dir string) {
			write(t, filepath.Join(dir, pathGo), goMK+"x:\n")
			git(t, dir, "commit", "-q", "-am", "edit")
		}, want: []string{pathGo, "main", "pull"}},
		{name: "edit not committed", change: func(t *testing.T, _ env, _ *github, dir string) {
			write(t, filepath.Join(dir, pathCover), "x\n")
		}, want: []string{pathCover}},
		{name: "new helper", change: func(t *testing.T, _ env, _ *github, dir string) {
			write(t, filepath.Join(dir, "mk/go/new.sh"), "x\n")
		}, want: []string{"mk/go/new.sh"}},
		{name: "helper deleted", change: func(t *testing.T, _ env, _ *github, dir string) {
			if err := os.Remove(filepath.Join(dir, pathCover)); err != nil {
				t.Fatal(err)
			}
		}, want: []string{pathCover}},
		{name: "unit not pushed", key: "make/common", change: func(t *testing.T, _ env, _ *github, dir string) {
			write(t, filepath.Join(dir, "mk/common.mk"), "x:\n")
		}, want: []string{"mk/common.mk", "main", "merge"}},
		{name: "no such unit", key: "make/python", want: []string{"mk/python.mk"}},
		{name: "behind on GitHub", change: func(t *testing.T, e env, _ *github, dir string) {
			seed(t, e, 2, "test:\n\techo v2\n")
			// The local file does not count.
			if err := instance.SetSynced(dir, ".", unitGo, instance.Synced{Version: 2, Path: pathGo}); err != nil {
				t.Fatal(err)
			}
		}, want: []string{"update", "version 2 first"}},
		{name: "one open", change: func(_ *testing.T, _ env, g *github, _ string) {
			g.open = []string{"https://github.com/me/api/pull/9"}
		}, want: []string{"https://github.com/me/api/pull/9"}},
		{name: "signed out", change: func(_ *testing.T, _ env, g *github, _ string) {
			g.signedOut = errors.New("run gh auth login")
		}, want: []string{"gh auth login"}},
		{name: "not on GitHub", change: func(t *testing.T, _ env, _ *github, dir string) {
			git(t, dir, "remote", "remove", "origin")
		}, want: []string{"origin is not on GitHub"}},
		{name: "not registered there", change: func(t *testing.T, _ env, _ *github, dir string) {
			yml, err := os.ReadFile(filepath.Join(dir, ".fripouille.yml"))
			if err != nil {
				t.Fatal(err)
			}
			git(t, dir, "rm", "-q", ".fripouille.yml")
			git(t, dir, "commit", "-q", "-m", "gone")
			push(t, dir)
			write(t, filepath.Join(dir, ".fripouille.yml"), string(yml))
		}, want: []string{"has no .fripouille.yml", "push it first"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e, g, dir := published(t)
			if tt.change != nil {
				tt.change(t, e, g, dir)
			}
			before := git(t, e.store.Dir(), "rev-parse", "HEAD")
			if tt.key == "" {
				tt.key = unitGo
			}
			_, err := adopt.Make(context.Background(), e.prOptions(g, dir, tt.key))
			if err == nil {
				t.Fatal("no error")
			}
			for _, w := range tt.want {
				if !strings.Contains(err.Error(), w) {
					t.Errorf("error %q lacks %q", err, w)
				}
			}
			if git(t, e.store.Dir(), "rev-parse", "HEAD") != before || g.branches(t) != "" {
				t.Error("something changed")
			}
		})
	}
}

func TestPull_outsideAnInstance(t *testing.T) {
	e, g := newEnv(t), newGitHub(t)
	if _, err := adopt.Make(context.Background(), e.prOptions(g, e.root, unitGo)); err == nil || !strings.Contains(err.Error(), "instance") {
		t.Errorf("error = %v", err)
	}
}

func TestPull_failsAfterTheVersionIsSaved(t *testing.T) {
	e, g, dir := published(t)
	o := e.prOptions(g, dir, unitGo)
	hook := filepath.Join(g.bare(), "hooks", "pre-receive")
	write(t, hook, "#!/bin/sh\nexit 1\n")
	if err := os.Chmod(hook, 0o700); err != nil { //nolint:gosec // a hook to run
		t.Fatal(err)
	}
	p, err := adopt.Make(context.Background(), o)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = adopt.Open(context.Background(), o, p); err == nil || !strings.Contains(err.Error(), "again") || !strings.Contains(err.Error(), "push") {
		t.Errorf("error = %v, want one saying to run the command again", err)
	}
	if h, _ := e.store.Hub(); h.Units[unitGo].Latest() != 1 {
		t.Error("the version is not in the store")
	}
	if err := os.Remove(hook); err != nil {
		t.Fatal(err)
	}

	g.refusePull = true
	if p, err = adopt.Make(context.Background(), o); err != nil {
		t.Fatal(err)
	}
	if _, err = adopt.Open(context.Background(), o, p); err == nil || !strings.Contains(err.Error(), "https://github.com/me/api/compare/main..."+branch1) {
		t.Errorf("error = %v, want one with the address to open it at", err)
	}

	g.refusePull = false
	openPull(t, o)
	if h, _ := e.store.Hub(); h.Units[unitGo].Latest() != 1 {
		t.Errorf("latest = %d, want 1 still", h.Units[unitGo].Latest())
	}
	if got := g.recorded(t, "frip/adopt-2026-12-26-2").Synced["."][unitGo].Version; got != 1 {
		t.Errorf("recorded version %d", got)
	}
}

func TestPull_severalOnlyNewVersionsAreCreated(t *testing.T) {
	e, g, dir := published(t)
	seed(t, e, 1, goMK)
	p, _ := openPull(t, e.prOptions(g, dir, unitGo, "github/audit-go"))
	got := []bool{p.Units[0].Created, p.Units[1].Created}
	if !reflect.DeepEqual(got, []bool{false, true}) {
		t.Errorf("created = %v", got)
	}
	if msg := git(t, e.store.Dir(), "log", "-1", "--format=%s"); msg != "adopt github/audit-go v1 from api" {
		t.Errorf("store commit = %q", msg)
	}
}

func TestPull_tooManyToName(t *testing.T) {
	e, g := newEnv(t), newGitHub(t)
	dir := filepath.Join(e.root, "api")
	var keys []string
	for _, name := range []string{"cli", "common", "go", "openspec", "python", "rust", "swift", "tdd", "typescript"} {
		write(t, filepath.Join(dir, ".agents", "rules", name+".md"), name+"\n")
		keys = append(keys, "agents/"+name)
	}
	for _, name := range []string{"deai", "ponytail", "troglodyte"} {
		write(t, filepath.Join(dir, ".agents", "skills", name, "SKILL.md"), name+"\n")
		keys = append(keys, "agents/"+name)
	}
	goCLI(t, dir)
	g.publish(t, dir)
	openPull(t, e.prOptions(g, dir, keys...))
	if g.pulls[0].Title != "chore: frip adopt 12 units" {
		t.Errorf("title = %q", g.pulls[0].Title)
	}
	for _, k := range keys {
		if !strings.Contains(g.pulls[0].Body, "`"+k+"` version 1") {
			t.Errorf("description lacks %s:\n%s", k, g.pulls[0].Body)
		}
	}
}
