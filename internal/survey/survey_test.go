package survey_test

import (
	"context"
	"crypto/sha256"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/gotofritz/fripouille/internal/config"
	"github.com/gotofritz/fripouille/internal/gitx"
	"github.com/gotofritz/fripouille/internal/report"
	"github.com/gotofritz/fripouille/internal/survey"
)

func TestMain(m *testing.M) {
	for k, v := range map[string]string{"GIT_CONFIG_GLOBAL": os.DevNull, "GIT_CONFIG_NOSYSTEM": "1", "GIT_CONFIG_COUNT": "0"} {
		if err := os.Setenv(k, v); err != nil {
			panic(err)
		}
	}
	os.Exit(m.Run())
}

func git(t *testing.T, dir string, args ...string) {
	t.Helper()
	full := append([]string{"-c", "user.name=t", "-c", "user.email=t@example.com", "-c", "init.defaultBranch=main", "-C", dir}, args...)
	cmd := exec.Command("git", full...)
	cmd.Env = append(os.Environ(), "GIT_AUTHOR_DATE=2026-11-28T10:00:00Z", "GIT_COMMITTER_DATE=2026-11-28T10:00:00Z")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

// repo makes a git repository at dir with one commit and an optional origin.
func repo(t *testing.T, dir, origin string) {
	t.Helper()
	write(t, filepath.Join(dir, "Makefile"), "all:\n\ttouch created-by-make\n")
	git(t, dir, "init", "-q")
	git(t, dir, "add", ".")
	git(t, dir, "commit", "-q", "-m", "init")
	if origin != "" {
		git(t, dir, "remote", "add", "origin", origin)
	}
}

func fixedNow() time.Time { return time.Date(2026, 12, 23, 10, 0, 0, 0, time.UTC) }

func run(t *testing.T, opts survey.Options) survey.Result {
	t.Helper()
	if opts.Git == nil {
		opts.Git = gitx.NewRunner()
	}
	opts.Now = fixedNow
	res, err := survey.Run(context.Background(), opts)
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	return res
}

func TestRun_plainAndWorktreeLayouts(t *testing.T) {
	root := t.TempDir()
	repo(t, filepath.Join(root, "project1", "main"), "git@github.com:acme/project1.git")
	repo(t, filepath.Join(root, "clientA", "project2", "main"), "https://github.com/acme/project2.git")
	write(t, filepath.Join(root, "notes", "main", "todo.txt"), "x")
	write(t, filepath.Join(root, "drafts", "x.txt"), "x")

	res := run(t, survey.Options{Root: root, Config: config.Survey{RootSubpath: "main", MaxDepth: 2}})
	rep := res.Report

	if rep.SurveyedAt != "2026-12-23T10:00:00Z" || rep.Root != root {
		t.Errorf("surveyed_at/root = %q %q", rep.SurveyedAt, rep.Root)
	}
	var names []string
	for n := range rep.ByProject {
		names = append(names, n)
	}
	sort.Strings(names)
	if want := []string{"clientA/project2", "notes", "project1"}; !reflect.DeepEqual(names, want) {
		t.Errorf("projects = %q, want %q", names, want)
	}
	p1 := rep.ByProject["project1"]
	if p1.Path != filepath.Join(root, "project1", "main") || p1.GitHub != "acme/project1" || p1.Branch != "main" || p1.Head == "" {
		t.Errorf("project1 = %+v", p1)
	}
	if got := rep.ByProject["clientA/project2"].GitHub; got != "acme/project2" {
		t.Errorf("project2 github = %q", got)
	}
	notes := rep.ByProject["notes"]
	if notes.GitHub != "" || notes.Branch != "" || notes.Head != "" {
		t.Errorf("notes has git facts: %+v", notes)
	}
	if len(rep.Skipped) != 1 || rep.Skipped[0].Path != "drafts" {
		t.Errorf("skipped = %+v, want drafts", rep.Skipped)
	}
	if len(res.Warnings) != 1 || !strings.Contains(res.Warnings[0], "notes/main") {
		t.Errorf("warnings = %q, want one naming notes/main", res.Warnings)
	}
}

func TestRun_ignoreFromConfig(t *testing.T) {
	root := t.TempDir()
	repo(t, filepath.Join(root, "a"), "")
	repo(t, filepath.Join(root, "archive", "old"), "")
	res := run(t, survey.Options{Root: root, Config: config.Survey{MaxDepth: 2, Ignore: []string{"archive/"}}})
	if _, ok := res.Report.ByProject["archive/old"]; ok || len(res.Report.ByProject) != 1 {
		t.Errorf("projects = %v, want only a", res.Report.ByProject)
	}
}

func TestRun_relativeRootIsMadeAbsolute(t *testing.T) {
	root := t.TempDir()
	repo(t, filepath.Join(root, "a"), "")
	t.Chdir(root)
	res := run(t, survey.Options{Root: ".", Config: config.Survey{MaxDepth: 2}})
	if !filepath.IsAbs(res.Report.Root) {
		t.Errorf("root = %q, want an absolute path", res.Report.Root)
	}
}

func TestRun_rootErrors(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "nope")
	_, err := survey.Run(context.Background(), survey.Options{Root: missing, Git: gitx.NewRunner(), Now: fixedNow})
	if err == nil || !strings.Contains(err.Error(), missing) {
		t.Errorf("Run() error = %v, want one naming %s", err, missing)
	}
}

func TestRun_cancelled(t *testing.T) {
	root := t.TempDir()
	repo(t, filepath.Join(root, "a"), "")
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := survey.Run(ctx, survey.Options{Root: root, Config: config.Survey{MaxDepth: 2}, Git: gitx.NewRunner(), Now: fixedNow}); err == nil {
		t.Error("Run() error = nil for a cancelled context")
	}
}

func TestRun_withoutGit(t *testing.T) {
	root := t.TempDir()
	repo(t, filepath.Join(root, "a"), "git@github.com:acme/a.git")
	repo(t, filepath.Join(root, "b"), "")
	t.Setenv("PATH", "")

	res := run(t, survey.Options{Root: root, Config: config.Survey{MaxDepth: 2}, Git: gitx.NewRunner()})

	if len(res.Report.ByProject) != 2 {
		t.Fatalf("projects = %v, want a and b", res.Report.ByProject)
	}
	for name, p := range res.Report.ByProject {
		if p.GitHub != "" || p.Branch != "" || p.Head != "" {
			t.Errorf("%s has git facts without git: %+v", name, p)
		}
	}
	if len(res.Warnings) != 1 || !strings.Contains(res.Warnings[0], "git") {
		t.Errorf("warnings = %q, want exactly one about git", res.Warnings)
	}
}

// snapshot records every file and directory under root: for files the
// content hash, mode and modification time, for directories the mode only.
// A created or deleted entry shows up as a changed key set, so directory
// times add nothing, and NTFS updates them lazily, after the fixture is
// built. .git is included, so refs are covered too.
func snapshot(t *testing.T, root string) map[string]string {
	t.Helper()
	out := map[string]string{}
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		entry := info.Mode().String()
		if d.Type().IsRegular() {
			entry += fmt.Sprintf(" %d", info.ModTime().UnixNano())
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			entry += fmt.Sprintf(" %x", sha256.Sum256(data))
		}
		out[path] = entry
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func TestRun_readOnly(t *testing.T) {
	root := t.TempDir()
	repo(t, filepath.Join(root, "a", "main"), "git@github.com:acme/a.git")
	write(t, filepath.Join(root, "notes", "main", "x.txt"), "x")
	before := snapshot(t, root)

	run(t, survey.Options{Root: root, Config: config.Survey{RootSubpath: "main", MaxDepth: 2}})

	after := snapshot(t, root)
	if !reflect.DeepEqual(before, after) {
		for k, v := range after {
			if before[k] != v {
				t.Errorf("changed or created: %s", k)
			}
		}
		for k := range before {
			if _, ok := after[k]; !ok {
				t.Errorf("deleted: %s", k)
			}
		}
	}
	if _, err := os.Stat(filepath.Join(root, "a", "main", "created-by-make")); err == nil {
		t.Error("the Makefile's default target ran")
	}
}

func TestRun_reportRendersStably(t *testing.T) {
	root := t.TempDir()
	repo(t, filepath.Join(root, "a"), "git@github.com:acme/a.git")
	render := func() string {
		var b strings.Builder
		if err := report.Write(&b, run(t, survey.Options{Root: root, Config: config.Survey{MaxDepth: 2}}).Report, "yaml"); err != nil {
			t.Fatal(err)
		}
		return b.String()
	}
	if first, second := render(), render(); first != second {
		t.Errorf("two surveys of the same tree differ:\n%s\n---\n%s", first, second)
	}
}
