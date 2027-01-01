package refresh_test

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gotofritz/fripouille/internal/gitx"
	"github.com/gotofritz/fripouille/internal/refresh"
	"github.com/gotofritz/fripouille/internal/status"
)

func git(t *testing.T, dir string, args ...string) string {
	t.Helper()
	full := append([]string{"-c", "user.name=t", "-c", "user.email=t@example.com", "-c", "init.defaultBranch=main", "-C", dir}, args...)
	cmd := exec.Command("git", full...)
	cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL="+os.DevNull, "GIT_CONFIG_NOSYSTEM=1")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

// state is everything of dir that a pull could change.
func state(t *testing.T, dir string) string {
	t.Helper()
	readme, _ := os.ReadFile(filepath.Join(dir, "README.md"))
	return git(t, dir, "for-each-ref") + "\n" + git(t, dir, "rev-parse", "HEAD") + "\n" + git(t, dir, "status", "--porcelain", "-b") + "\n" + string(readme)
}

func TestRun(t *testing.T) {
	root := t.TempDir()
	origin, seed := filepath.Join(root, "origin.git"), filepath.Join(root, "seed")
	git(t, root, "init", "-q", "--bare", origin)
	// Or a push starts a gc there that outlives the test.
	git(t, root, "-C", origin, "config", "receive.autogc", "false")
	git(t, root, "clone", "-q", origin, seed)
	write(t, filepath.Join(seed, "README.md"), "one")
	git(t, seed, "add", ".")
	git(t, seed, "commit", "-q", "-m", "one")
	git(t, seed, "push", "-q", "origin", "HEAD:main")

	behind := status.Copy{State: status.CopyBehind, DefaultBranch: "main", Branch: "main"}
	on := func(branch string) status.Copy {
		c := behind
		c.Branch = branch
		return c
	}
	cases := []struct {
		name string
		copy status.Copy
		prep func(dir string)
		left string // in the reason, "" for one that is pulled
		same bool   // no ref moves either
	}{
		{"broken", behind, func(dir string) { git(t, dir, "remote", "set-url", "origin", filepath.Join(root, "gone")) }, "git fetch", true},
		{"clean", behind, func(string) {}, "", false},
		{"detached", on(""), func(dir string) { git(t, dir, "checkout", "-q", "--detach") }, "no branch is checked out", true},
		{"diverged", behind, func(dir string) { git(t, dir, "commit", "-q", "--allow-empty", "-m", "mine") }, "commits that GitHub does not", false},
		{"modified", behind, func(dir string) { write(t, filepath.Join(dir, "README.md"), "mine") }, "unsaved changes", true},
		{"other", on("fix/typo"), func(dir string) { git(t, dir, "checkout", "-q", "-b", "fix/typo") }, "fix/typo", true},
		{"staged", behind, func(dir string) {
			write(t, filepath.Join(dir, "README.md"), "mine")
			git(t, dir, "add", ".")
		}, "unsaved changes", true},
		{"untracked", behind, func(dir string) { write(t, filepath.Join(dir, "todo.txt"), "mine") }, "", false},
	}
	insts, before := map[string]status.Instance{}, map[string]string{}
	for _, tc := range cases {
		dir := filepath.Join(root, tc.name)
		git(t, root, "clone", "-q", origin, dir)
		tc.prep(dir)
		insts[tc.name] = status.Instance{Path: dir, Copy: &tc.copy}
		before[tc.name] = state(t, dir)
	}
	// Not behind, so nothing is said about its unsaved changes.
	insts["current"] = status.Instance{Path: insts["modified"].Path, Copy: &status.Copy{State: status.CopyCurrent, DefaultBranch: "main", Branch: "main"}}
	insts["local"] = status.Instance{Path: seed}

	write(t, filepath.Join(seed, "README.md"), "two")
	git(t, seed, "commit", "-qam", "two")
	git(t, seed, "push", "-q", "origin", "HEAD:main")

	got := refresh.Run(context.Background(), gitx.NewRunner(), insts)
	if len(got) != len(cases) {
		t.Fatalf("Run() = %v, want one result for each of the %d that are behind", got, len(cases))
	}
	for i, tc := range cases {
		dir := insts[tc.name].Path
		if got[i].Name != tc.name {
			t.Errorf("result %d is about %s, want %s", i, got[i].Name, tc.name)
		}
		if tc.left == "" {
			if head := git(t, dir, "rev-parse", "main"); got[i].Left != nil || head != git(t, seed, "rev-parse", "HEAD") {
				t.Errorf("%s: left: %v, main at %s", tc.name, got[i].Left, head)
			}
			if tc.name == "untracked" {
				if todo, err := os.ReadFile(filepath.Join(dir, "todo.txt")); err != nil || string(todo) != "mine" {
					t.Errorf("todo.txt = %q, %v, want it kept", todo, err)
				}
			}
			continue
		}
		if got[i].Left == nil || !strings.Contains(got[i].Left.Error(), tc.left) {
			t.Errorf("%s: left = %v, want %q in it", tc.name, got[i].Left, tc.left)
		}
		after := state(t, dir)
		if tc.same && after != before[tc.name] {
			t.Errorf("%s changed:\n%s\nwas\n%s", tc.name, after, before[tc.name])
		}
		if !tc.same && !strings.Contains(before[tc.name], git(t, dir, "rev-parse", "main")) {
			t.Errorf("%s: main moved", tc.name)
		}
	}
}
