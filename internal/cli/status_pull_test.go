package cli

import (
	"path/filepath"
	"strings"
	"testing"
)

func commitOf(t *testing.T, dir, rev string) string {
	t.Helper()
	return strings.TrimSpace(gitT(t, dir, "rev-parse", rev))
}

// newCopiesEnv has an instance on GitHub for each of names, all behind but
// for "current". It returns the commit that main is at there, by name.
func newCopiesEnv(t *testing.T, names ...string) (env, map[string]string) {
	t.Helper()
	e, github, latest := newEnv(t), t.TempDir(), map[string]string{}
	answers := map[string]string{}
	for _, name := range names {
		dir := filepath.Join(e.root, name)
		writeFile(t, filepath.Join(dir, ".fripouille.yml"), "components: {}\n")
		writeFile(t, filepath.Join(dir, "Makefile"), "help:\n\techo\n")
		cleanRepo(t, dir)
		gitIn(t, dir, "branch", "-M", "main")
		if name != "current" { // merged on GitHub, and not pulled
			writeFile(t, filepath.Join(dir, "Makefile"), "help:\n\techo\ninstall:\n\techo\nlint:\n\techo\ntest:\n\techo\nqa:\n\techo\n")
			gitIn(t, dir, "commit", "-qam", "two")
		}
		latest[name] = commitOf(t, dir, "HEAD")
		gitIn(t, github, "clone", "-q", "--bare", dir, "me/"+name+".git")
		// Or a push starts a gc there that outlives the test.
		gitIn(t, github, "-C", "me/"+name+".git", "config", "receive.autogc", "false")
		if name != "current" {
			gitIn(t, dir, "reset", "-q", "--hard", "HEAD~")
		}
		gitIn(t, dir, "remote", "add", "origin", "git@github.com:me/"+name+".git")
		answers["repos/me/"+name] = `{"full_name":"me/` + name + `","default_branch":"main"}`
		answers["repos/me/"+name+"/branches/main"] = `{"commit":{"sha":"` + latest[name] + `"}}`
	}
	fakeGH(t, answers)
	fakeSSH(t, github)
	return e, latest
}

const behindIssue = "'behind GitHub: main has newer commits'"

func TestStatus_behind(t *testing.T) {
	e, _ := newCopiesEnv(t, "a", "b", "current")
	before := tree(t, e.root)
	stdout, stderr, err := runStatus(t, e.root, "--root", e.root)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Count(stdout, "issues:\n      - "+behindIssue+"\n"); got != 2 {
		t.Errorf("%d instances have it as their first issue, want 2:\n%s", got, stdout)
	}
	if want := "warning: 2 copies are behind GitHub, and their issues may be solved there already: run frip status --pull\n"; stderr != want {
		t.Errorf("stderr = %q, want %q", stderr, want)
	}
	after := tree(t, e.root)
	for path, content := range before {
		if after[path] != content {
			t.Errorf("status changed %s", path)
		}
	}
	if len(after) != len(before) {
		t.Error("status made or removed files")
	}
}

func TestStatus_pull(t *testing.T) {
	e, latest := newCopiesEnv(t, "a", "b", "current", "dirty")
	writeFile(t, filepath.Join(e.root, "dirty", "Makefile"), "help:\n\techo mine\n")
	writeFile(t, filepath.Join(e.root, "b", "todo.txt"), "mine")
	writeFile(t, filepath.Join(e.root, "current", "todo.txt"), "mine")
	stdout, stderr, err := runStatus(t, e.root, "--root", e.root, "--pull")
	if err != nil {
		t.Fatal(err)
	}
	want := "pulled a\npulled b\nwarning: dirty not pulled: it has unsaved changes\n" +
		"warning: 1 copy is behind GitHub, and its issues may be solved there already\n"
	if stderr != want {
		t.Errorf("stderr = %q, want %q", stderr, want)
	}
	for _, name := range []string{"a", "b"} {
		if got := commitOf(t, filepath.Join(e.root, name), "main"); got != latest[name] {
			t.Errorf("%s: main is at %s, want %s", name, got, latest[name])
		}
	}
	if got := strings.Count(stdout, behindIssue); got != 1 {
		t.Errorf("%d are reported as behind, want only dirty:\n%s", got, stdout)
	}
	// What was merged on GitHub solved a's and b's issues, not dirty's and current's.
	if got := strings.Count(stdout, "missing targets"); got != 2 {
		t.Errorf("%d have missing targets, want 2:\n%s", got, stdout)
	}
}

func TestStatus_pullNothing(t *testing.T) {
	e, _ := newCopiesEnv(t, "current")
	before := tree(t, e.root)
	_, stderr, err := runStatus(t, e.root, "--root", e.root, "--pull")
	if err != nil || stderr != "" {
		t.Errorf("status --pull = %q, %v, want nothing said", stderr, err)
	}
	if after := tree(t, e.root); len(after) != len(before) {
		t.Error("status --pull wrote files")
	}
}

func TestStatus_pullInsideAnInstance(t *testing.T) {
	e, latest := newCopiesEnv(t, "a", "b")
	_, stderr, err := runStatus(t, filepath.Join(e.root, "a"), "--root", e.root, "--pull")
	if err != nil || stderr != "pulled a\n" {
		t.Errorf("status --pull = %q, %v, want only a pulled", stderr, err)
	}
	if got := commitOf(t, filepath.Join(e.root, "b"), "main"); got == latest["b"] {
		t.Error("b was pulled")
	}
}
