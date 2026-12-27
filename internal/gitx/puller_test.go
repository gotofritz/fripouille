package gitx_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gotofritz/fripouille/internal/gitx"
)

// addOnGitHub commits a file and pushes it to origin's main.
func addOnGitHub(t *testing.T, origin, name, content string) string {
	t.Helper()
	other := filepath.Join(filepath.Dir(origin), "other")
	put(t, filepath.Join(other, name), content)
	gitDo(t, other, "add", "-f", ".")
	gitDo(t, other, "commit", "-q", "-m", name)
	gitDo(t, other, "push", "-q", "origin", "HEAD:main")
	return gitDo(t, other, "rev-parse", "HEAD")
}

func put(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestPuller(t *testing.T) {
	ctx, p := context.Background(), gitx.NewPuller(gitx.NewRunner())

	t.Run("behind", func(t *testing.T) {
		origin, clone, _ := behindClone(t)
		newest := addOnGitHub(t, origin, "new.txt", "new")
		hooks := t.TempDir()
		for _, name := range []string{"post-merge", "reference-transaction"} {
			if err := os.WriteFile(filepath.Join(hooks, name), []byte("#!/bin/sh\ntouch '"+hooks+"/ran'\n"), 0o700); err != nil { //nolint:gosec // a hook has to be executable
				t.Fatal(err)
			}
		}
		gitDo(t, clone, "config", "core.hooksPath", hooks)
		if err := p.Pull(ctx, clone, "main"); err != nil {
			t.Fatal(err)
		}
		if got := gitDo(t, clone, "rev-parse", "main"); got != newest {
			t.Errorf("main is at %s, want %s", got, newest)
		}
		if got, err := os.ReadFile(filepath.Join(clone, "new.txt")); err != nil || string(got) != "new" {
			t.Errorf("new.txt = %q, %v", got, err)
		}
		if _, err := os.Stat(filepath.Join(hooks, "ran")); err == nil {
			t.Error("a hook ran")
		}
		if got := gitDo(t, clone, "status", "--porcelain"); got != "" {
			t.Errorf("not clean after: %s", got)
		}
	})

	t.Run("both have new commits", func(t *testing.T) {
		_, clone, _ := behindClone(t)
		gitDo(t, clone, "commit", "-q", "--allow-empty", "-m", "mine")
		before := gitDo(t, clone, "rev-parse", "main")
		if err := p.Pull(ctx, clone, "main"); !errors.Is(err, gitx.ErrDiverged) {
			t.Errorf("Pull() = %v, want ErrDiverged", err)
		}
		if after := gitDo(t, clone, "rev-parse", "main"); after != before {
			t.Errorf("main moved to %s", after)
		}
	})

	t.Run("ignored file in the way", func(t *testing.T) {
		origin, clone, _ := behindClone(t)
		newest := addOnGitHub(t, origin, ".env.example", "theirs")
		put(t, filepath.Join(clone, ".git", "info", "exclude"), ".env*\n")
		put(t, filepath.Join(clone, ".env.example"), "mine")
		if err := p.Pull(ctx, clone, "main"); err != nil {
			t.Fatal(err)
		}
		if got, _ := os.ReadFile(filepath.Join(clone, ".env.example")); string(got) != "theirs" {
			t.Errorf(".env.example = %q, want the one from GitHub", got)
		}
		if got := gitDo(t, clone, "rev-parse", "main"); got != newest {
			t.Errorf("main is at %s, want %s", got, newest)
		}
	})

	t.Run("untracked file in the way", func(t *testing.T) {
		origin, clone, _ := behindClone(t)
		addOnGitHub(t, origin, "a.txt", "theirs")
		addOnGitHub(t, origin, "todo.txt", "theirs")
		put(t, filepath.Join(clone, "todo.txt"), "mine")
		before := gitDo(t, clone, "rev-parse", "main")
		err := p.Pull(ctx, clone, "main")
		if err == nil || !strings.Contains(err.Error(), "todo.txt") || strings.Contains(err.Error(), "\n") {
			t.Errorf("Pull() = %v, want one line naming the file", err)
		}
		if got, _ := os.ReadFile(filepath.Join(clone, "todo.txt")); string(got) != "mine" {
			t.Errorf("todo.txt = %q, want it kept", got)
		}
		if got := gitDo(t, clone, "status", "--porcelain"); got != "?? todo.txt" {
			t.Errorf("status = %q, want only the untracked file", got)
		}
		if after := gitDo(t, clone, "rev-parse", "main"); after != before {
			t.Errorf("main moved to %s", after)
		}
	})

	t.Run("fetch refused", func(t *testing.T) {
		origin, clone, _ := behindClone(t)
		if err := os.RemoveAll(origin); err != nil {
			t.Fatal(err)
		}
		if err := p.Pull(ctx, clone, "main"); err == nil || strings.Contains(err.Error(), "\n") {
			t.Errorf("Pull() = %v, want one line", err)
		}
	})
}
