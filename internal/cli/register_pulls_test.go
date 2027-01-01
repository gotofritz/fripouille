package cli

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/gotofritz/fripouille/internal/hub"
	"github.com/gotofritz/fripouille/internal/instance"
)

const branch1 = "frip/discover-2026-12-26-1"

func pullOf(repo string) string { return "https://github.com/me/" + repo + "/pull/7" }

// newGitHubEnv is newEnv with the new repositories b and c, which GitHub has
// in the returned folder.
func newGitHubEnv(t *testing.T) (e env, bare string) {
	t.Helper()
	e, bare = newEnv(t), t.TempDir()
	fakeSSH(t, bare)
	for _, name := range []string{"b", "c"} {
		dir := filepath.Join(e.root, name)
		cleanRepo(t, dir)
		gitIn(t, bare, "init", "-q", "--bare", "me/"+name+".git")
		// Or a push starts a gc there that outlives the test.
		gitIn(t, bare, "-C", "me/"+name+".git", "config", "receive.autogc", "false")
		gitIn(t, dir, "remote", "add", "origin", "git@github.com:me/"+name+".git")
		gitIn(t, dir, "push", "-q", "origin", "HEAD:main")
	}
	return e, bare
}

func gitOut(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	cmd.Env = gitEnv()
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func (e env) discoverPR(t *testing.T, g *fakePulls, p *scripted, args ...string) (stdout, stderr string) {
	t.Helper()
	stdout, stderr, err := e.runWith(t, g, e.root, p, true, append([]string{"--pr"}, args...)...)
	if err != nil {
		t.Fatalf("%v\n%s", err, stderr)
	}
	return stdout, stderr
}

func hasFile(e env, name string) bool { return exists(filepath.Join(e.root, name, instance.FileName)) }

func wantStatus(t *testing.T, stdout string, want map[string]string) {
	t.Helper()
	_, projects, _ := strings.Cut(stdout, "by_project:")
	got := map[string]string{}
	name := ""
	for _, l := range strings.Split(projects, "\n") {
		if strings.HasPrefix(l, "  ") && strings.TrimLeft(l, " ") == l[2:] {
			name = strings.TrimSuffix(l[2:], ":")
		}
		if s, ok := strings.CutPrefix(l, "    status: "); ok {
			got[name] = s
		}
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("status = %v, want %v", got, want)
	}
}

func TestDiscoverPR_createOne(t *testing.T) {
	e, bare := newGitHubEnv(t)
	b := filepath.Join(e.root, "b")
	// Work in progress that GitHub's main does not have.
	gitIn(t, b, "checkout", "-q", "-b", "feature")
	writeFile(t, filepath.Join(b, "ui", "package.json"), "{}\n")
	gitIn(t, b, "add", ".")
	gitIn(t, b, "commit", "-q", "-m", "ui")
	writeFile(t, filepath.Join(b, "main.go"), "package main // changed\n")
	before := gitOut(t, b, "status", "--porcelain", "--branch") + gitOut(t, b, "branch")

	g, p := &fakePulls{}, &scripted{answers: []Choice{Create, Skip}}
	stdout, stderr := e.discoverPR(t, g, p)

	if want := []string{"b", "c"}; !reflect.DeepEqual(p.asked, want) {
		t.Errorf("asked %v, want %v", p.asked, want)
	}
	if p.components[0] != ". (cli)" {
		t.Errorf("components in the question: %q", p.components[0])
	}
	if after := gitOut(t, b, "status", "--porcelain", "--branch") + gitOut(t, b, "branch"); after != before || hasFile(e, "b") {
		t.Errorf("the local copy changed:\n%s\nwas\n%s", after, before)
	}
	wantStatus(t, stdout, map[string]string{"b": "waiting", "c": "new"})
	wantLines(t, stderr, "b: opened "+pullOf("b"), "waiting: b: ")

	remote := filepath.Join(bare, "me", "b.git")
	if got := gitOut(t, remote, "diff", "--name-only", "main", branch1); got != instance.FileName {
		t.Errorf("the pull request changes %q", got)
	}
	inst, warnings := instance.Parse([]byte(gitOut(t, remote, "show", branch1+":"+instance.FileName)))
	if want := map[string][]string{".": {"cli"}}; !reflect.DeepEqual(inst.Components, want) || len(warnings) > 0 {
		t.Errorf("the file has %v, %v", inst.Components, warnings)
	}
	if want := []string{"me/b"}; !reflect.DeepEqual(g.opened, want) || len(g.merged) != 0 {
		t.Errorf("opened %v, merged %v", g.opened, g.merged)
	}
	if want := map[string]hub.Instance{"b": {Path: b, GitHub: "me/b", Pull: pullOf("b")}}; !reflect.DeepEqual(e.hub(t).Instances, want) {
		t.Errorf("hub = %+v", e.hub(t).Instances)
	}
	e.storeClean(t)
}

func TestDiscoverPR_description(t *testing.T) {
	e, _ := newGitHubEnv(t)
	c := filepath.Join(e.root, "c")
	writeFile(t, filepath.Join(c, "tools", "go.mod"), "module tools\n")
	gitIn(t, c, "add", ".")
	gitIn(t, c, "commit", "-q", "-m", "tools")
	gitIn(t, c, "push", "-q", "origin", "HEAD:main")

	g := &fakePulls{}
	_, stderr := e.discoverPR(t, g, &scripted{answers: []Choice{Create, Create}})
	if len(g.requests) != 2 || len(g.merged) != 0 {
		t.Fatalf("requests %+v, merged %v", g.requests, g.merged)
	}
	wantLines(t, g.requests[0].Body, "- `.`: cli", "file names", "app, browser-extension, cli, django, fastapi, htmx, starlette")
	if strings.Contains(g.requests[0].Body, "found no tags") {
		t.Errorf("every component has tags in\n%s", g.requests[0].Body)
	}
	wantLines(t, g.requests[1].Body, "- `tools`: no tags", "found no tags for `tools`", "app, browser-extension, cli, django, fastapi, htmx, starlette")
	if !strings.HasPrefix(g.requests[0].Title, "chore: ") || g.requests[0].Head != branch1 {
		t.Errorf("request = %+v", g.requests[0])
	}
	wantLines(t, stderr, "c: opened "+pullOf("c")+", for you to merge")
}

func TestDiscoverPR_withoutTerminal(t *testing.T) {
	e, _ := newGitHubEnv(t)
	g := &fakePulls{openIn: map[string][]string{}}
	stdout, stderr, err := e.runWith(t, g, e.root, nil, false, "--pr")
	if err != nil || len(g.opened) != 0 {
		t.Fatalf("opened %v, %v", g.opened, err)
	}
	wantLines(t, stderr, "new: b (", "frip discover --create --pr")
	wantStatus(t, stdout, map[string]string{"b": "new", "c": "new"})

	stdout, _, err = e.runWith(t, g, e.root, nil, false, "--create", "--pr")
	if err != nil || len(g.opened) != 2 {
		t.Fatalf("opened %v, %v", g.opened, err)
	}
	wantStatus(t, stdout, map[string]string{"b": "waiting", "c": "waiting"})

	// Again, before anything is merged.
	g.openIn = map[string][]string{"me/b": {pullOf("b")}, "me/c": {pullOf("c")}}
	stdout, _, err = e.runWith(t, g, e.root, nil, false, "--create", "--pr")
	if err != nil || len(g.opened) != 2 {
		t.Errorf("the second run: opened %v, %v", g.opened, err)
	}
	wantStatus(t, stdout, map[string]string{"b": "waiting", "c": "waiting"})
}

// waiting is newGitHubEnv with a pull request open in b, and c ignored.
func waiting(t *testing.T) (e env, bare string) {
	t.Helper()
	e, bare = newGitHubEnv(t)
	e.discoverPR(t, &fakePulls{}, &scripted{answers: []Choice{Create, Ignore}})
	return e, bare
}

// Without --pr, nothing is asked of GitHub: these runs have none.
func TestDiscover_waiting(t *testing.T) {
	e, _ := waiting(t)
	before := e.hub(t)
	p := &scripted{answers: []Choice{Create}}
	stdout, stderr, err := e.run(t, p, true)
	if err != nil || len(p.asked) != 0 || hasFile(e, "b") {
		t.Fatalf("asked %v, %v", p.asked, err)
	}
	wantStatus(t, stdout, map[string]string{"b": "waiting"})
	wantLines(t, stderr, "waiting: b: merge "+pullOf("b"), "pull", "frip discover --pr")
	for _, flag := range []string{"--create", "--ignore"} {
		if _, _, err := e.run(t, nil, false, flag); err != nil || hasFile(e, "b") || !reflect.DeepEqual(e.hub(t), before) {
			t.Errorf("%s: %v, hub %+v", flag, err, e.hub(t))
		}
	}
}

func TestDiscover_waitingIsOver(t *testing.T) {
	e, bare := waiting(t)
	b := filepath.Join(e.root, "b")
	remote := filepath.Join(bare, "me", "b.git")
	gitIn(t, remote, "update-ref", "refs/heads/main", branch1)

	// Merged, not pulled.
	g := &fakePulls{}
	stdout, stderr := e.discoverPR(t, g, &scripted{answers: []Choice{Create}})
	if len(g.opened) != 0 {
		t.Errorf("opened %v", g.opened)
	}
	wantStatus(t, stdout, map[string]string{"b": "waiting"})
	wantLines(t, stderr, "b: main on GitHub has .fripouille.yml: run git pull in "+b)
	if strings.Contains(stderr, "waiting: b") {
		t.Errorf("told to merge it too:\n%s", stderr)
	}

	gitIn(t, b, "pull", "-q", "origin", "main")
	stdout, _, err := e.run(t, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	wantStatus(t, stdout, map[string]string{"b": "known"})
	if want := (hub.Instance{Path: b, GitHub: "me/b"}); e.hub(t).Instances["b"] != want {
		t.Errorf("hub = %+v", e.hub(t).Instances)
	}

	// Deleted to stop managing it.
	if err := os.Remove(filepath.Join(b, instance.FileName)); err != nil {
		t.Fatal(err)
	}
	p := &scripted{}
	if _, _, err := e.run(t, p, true); err != nil || !reflect.DeepEqual(p.asked, []string{"b"}) {
		t.Errorf("asked %v, %v", p.asked, err)
	}
}

// A new repository whose main has the file already, from another machine.
func TestDiscoverPR_registeredElsewhere(t *testing.T) {
	e, bare := waiting(t)
	gitIn(t, filepath.Join(bare, "me", "b.git"), "update-ref", "refs/heads/main", branch1)
	e.saveHub(t, hub.Hub{Ignored: e.hub(t).Ignored})
	p := &scripted{answers: []Choice{Create}}
	stdout, stderr := e.discoverPR(t, &fakePulls{}, p)
	if len(p.asked) != 0 {
		t.Errorf("asked %v", p.asked)
	}
	wantStatus(t, stdout, map[string]string{"b": "new"})
	wantLines(t, stderr, "run git pull in ")
}

func TestDiscoverPR_closed(t *testing.T) {
	e, _ := waiting(t)
	p := &scripted{answers: []Choice{Skip}}
	stdout, _ := e.discoverPR(t, &fakePulls{}, p)
	if !reflect.DeepEqual(p.asked, []string{"b"}) {
		t.Errorf("asked %v", p.asked)
	}
	wantStatus(t, stdout, map[string]string{"b": "new"})
	if len(e.hub(t).Instances) != 0 {
		t.Errorf("hub = %+v", e.hub(t).Instances)
	}
}

func TestDiscoverPR_needs(t *testing.T) {
	e, _ := newGitHubEnv(t)
	gitIn(t, filepath.Join(e.root, "b"), "remote", "remove", "origin")
	before := e.hub(t)

	p := &scripted{answers: []Choice{Create}}
	out := &fakePulls{signedOut: errors.New("gh is not signed in: run gh auth login")}
	if _, _, err := e.runWith(t, out, e.root, p, true, "--pr"); err == nil || !strings.Contains(err.Error(), "gh auth login") {
		t.Errorf("signed out: %v", err)
	}
	if _, _, err := e.runWith(t, &fakePulls{}, e.root, p, true, "--pr", "--ignore"); err == nil || !strings.Contains(err.Error(), "--ignore") {
		t.Errorf("--pr --ignore: %v", err)
	}
	if len(p.asked) != 0 || !reflect.DeepEqual(e.hub(t), before) {
		t.Errorf("asked %v, hub %+v", p.asked, e.hub(t))
	}

	g := &fakePulls{}
	stdout, stderr := e.discoverPR(t, g, p)
	if !reflect.DeepEqual(p.asked, []string{"c"}) || !reflect.DeepEqual(g.opened, []string{"me/c"}) {
		t.Errorf("asked %v, opened %v", p.asked, g.opened)
	}
	wantStatus(t, stdout, map[string]string{"b": "new", "c": "waiting"})
	wantLines(t, stderr, "warning: b: its origin is not on GitHub")
}

func TestDiscoverPR_failures(t *testing.T) {
	refusePush := func(t *testing.T, bare string, _ *fakePulls) {
		writeFile(t, filepath.Join(bare, "me/b.git/hooks/pre-receive"), "#!/bin/sh\nexit 1\n")
		if err := os.Chmod(filepath.Join(bare, "me/b.git/hooks/pre-receive"), 0o700); err != nil { //nolint:gosec // a hook to run
			t.Fatal(err)
		}
	}
	for _, tt := range []struct {
		name, want string
		breakIt    func(t *testing.T, bare string, g *fakePulls)
	}{
		{"push refused", "push " + branch1, refusePush},
		{"cannot be fetched", "b: failed: ", func(t *testing.T, bare string, _ *fakePulls) {
			if err := os.RemoveAll(filepath.Join(bare, "me", "b.git")); err != nil {
				t.Fatal(err)
			}
		}},
		{"pull request refused", "https://github.com/me/b/compare/main..." + branch1, func(_ *testing.T, _ string, g *fakePulls) {
			g.refusePull = map[string]bool{"me/b": true}
		}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			e, bare := newGitHubEnv(t)
			g := &fakePulls{}
			tt.breakIt(t, bare, g)
			stdout, stderr, err := e.runWith(t, g, e.root, nil, false, "--create", "--pr")
			if err == nil || !strings.Contains(err.Error(), "not registered: b") {
				t.Errorf("error = %v", err)
			}
			wantLines(t, stderr, "b: failed: ", tt.want, "c: opened ")
			wantStatus(t, stdout, map[string]string{"b": "new", "c": "waiting"})
			if h := e.hub(t); len(h.Instances) != 1 || h.Instances["c"].Pull != pullOf("c") {
				t.Errorf("hub = %+v", h.Instances)
			}
			e.storeClean(t)
		})
	}
}
