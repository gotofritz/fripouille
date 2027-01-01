package cli

import (
	"bytes"
	"context"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gotofritz/fripouille/internal/fingerprint"
	"github.com/gotofritz/fripouille/internal/gitx"
	"github.com/gotofritz/fripouille/internal/hub"
	"github.com/gotofritz/fripouille/internal/pulls"
	"github.com/gotofritz/fripouille/internal/store"
)

const (
	updV1 = "# tests\ntest:\n\tgo test ./...\n"
	updV2 = "# all tests\ntest:\n\tgo test ./...\n"
)

// updateEnv is a set up machine with one instance, a, synced to version 1
// of make/go while the store has version 2.
type updateEnv struct {
	initEnv
	inst string
}

func gitT(t *testing.T, dir string, args ...string) string {
	t.Helper()
	full := append([]string{"-c", "user.name=t", "-c", "user.email=t@example.com", "-c", "init.defaultBranch=main", "-C", dir}, args...)
	out, err := exec.Command("git", full...).CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return string(out)
}

func newUpdateEnv(t *testing.T) updateEnv {
	t.Helper()
	e := updateEnv{initEnv: newInitEnv(t)}
	e.inst = filepath.Join(e.cwd, "a")
	for p, c := range map[string]string{
		"go.mod":   "module a\n",
		"main.go":  "package main\n",
		"Makefile": "include mk/go.mk\n",
		"mk/go.mk": updV1,
		".fripouille.yml": "components:\n  .: { tags: [cli] }\nsynced:\n  .:\n    make/go: { version: 1, path: mk/go.mk }\n" +
			"not_needed:\n  .: [docs/readme, docs/user-guide, docs/developer-guide, tooling/dependabot]\n",
	} {
		full := filepath.Join(e.inst, p)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(c), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	gitT(t, e.inst, "init", "-q")
	gitT(t, e.inst, "add", ".")
	gitT(t, e.inst, "commit", "-q", "-m", "init")

	s := store.Open(e.defaultStore(), gitx.NewRunner())
	h := hub.Hub{Root: "~/work", Instances: map[string]hub.Instance{"a": {Path: e.inst}}, Units: map[string]hub.Unit{"make/go": {Versions: map[int]hub.Version{}}}}
	if err := s.Create(context.Background(), h); err != nil {
		t.Fatal(err)
	}
	files := map[string][]byte{}
	for n, mk := range map[int]string{1: updV1, 2: updV2} {
		h.Units["make/go"].Versions[n] = hub.Version{From: "a", Commit: "abc", Path: "mk/go.mk", Fingerprint: fingerprint.OfFiles(map[string][]byte{"go.mk": []byte(mk)})}
		files[store.VersionPath("make/go", n)+"/go.mk"] = []byte(mk)
	}
	if err := s.Commit(context.Background(), "versions", h, files); err != nil {
		t.Fatal(err)
	}
	return e
}

type confirmAnswers struct {
	answer bool
	asked  []string
}

func (c *confirmAnswers) Confirm(q string) (bool, error) {
	c.asked = append(c.asked, q)
	return c.answer, nil
}

// Tick keeps every row.
func (c *confirmAnswers) Tick(_ []group, ticks []bool, _, _ string) ([]bool, error) {
	return ticks, nil
}

func (e updateEnv) run(t *testing.T, c *confirmAnswers, cwd string, args ...string) (string, error) {
	t.Helper()
	return e.runWith(t, nil, c, cwd, args...)
}

func (e updateEnv) runWith(t *testing.T, g *fakePulls, c *confirmAnswers, cwd string, args ...string) (string, error) {
	t.Helper()
	cmd := newUpdateCmd(updateDeps{
		confirmer: func(io.Reader, io.Writer) confirmer { return c },
		terminal:  func(io.Reader, io.Writer) bool { return c != nil },
		getwd:     func() (string, error) { return cwd, nil },
		now:       func() time.Time { return time.Date(2026, 12, 25, 9, 0, 0, 0, time.UTC) },
		github:    func() pulls.GitHub { return g },
		sleep:     sleep,
	})
	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	cmd.SetArgs(args)
	err := cmd.Execute()
	return out.String(), err
}

func (e updateEnv) branches(t *testing.T) string {
	t.Helper()
	return strings.TrimSpace(gitT(t, e.inst, "branch", "--list", "frip/*"))
}

func TestUpdate_pipedOutput(t *testing.T) {
	e := newUpdateEnv(t)
	out, err := e.run(t, nil, e.inst)
	if err != nil {
		t.Fatal(err)
	}
	wantLines(t, out, "scope: a\n", "make/go 1 -> 2", "+# all tests", "--yes")
	if b := e.branches(t); b != "" {
		t.Errorf("branches = %q, want none", b)
	}
}

func TestUpdate_yes(t *testing.T) {
	e := newUpdateEnv(t)
	out, err := e.run(t, nil, e.cwd, "--yes")
	if err != nil {
		t.Fatal(err)
	}
	wantLines(t, out, "scope: every instance under", "frip/update-2026-12-25-1")
	if b := e.branches(t); b != "frip/update-2026-12-25-1" {
		t.Errorf("branches = %q", b)
	}
}

func TestUpdate_terminalReview(t *testing.T) {
	e := newUpdateEnv(t)
	no := &confirmAnswers{answer: false}
	if _, err := e.run(t, no, e.inst); err != nil {
		t.Fatal(err)
	}
	if len(no.asked) != 1 || e.branches(t) != "" {
		t.Errorf("declined: asked %v, branches %q", no.asked, e.branches(t))
	}
	yes := &confirmAnswers{answer: true}
	if _, err := e.run(t, yes, e.inst); err != nil {
		t.Fatal(err)
	}
	if e.branches(t) != "frip/update-2026-12-25-1" {
		t.Errorf("accepted: branches %q", e.branches(t))
	}
}

func TestUpdate_nothingToUpdate(t *testing.T) {
	e := newUpdateEnv(t)
	if _, err := e.run(t, nil, e.inst, "--yes"); err != nil {
		t.Fatal(err)
	}
	gitT(t, e.inst, "merge", "-q", "--ff-only", "frip/update-2026-12-25-1")
	c := &confirmAnswers{answer: true}
	out, err := e.run(t, c, e.inst)
	if err != nil {
		t.Fatal(err)
	}
	wantLines(t, out, "a: nothing to update")
	if len(c.asked) != 0 {
		t.Errorf("asked %v", c.asked)
	}
}

func TestUpdate_computedBlock(t *testing.T) {
	e := newUpdateEnv(t)
	writeFile(t, filepath.Join(e.inst, ".fripouille.yml"), strings.Replace(gitT(t, e.inst, "show", "HEAD:.fripouille.yml"), ", tooling/dependabot", "", 1))
	writeFile(t, filepath.Join(e.inst, ".github", "dependabot.yml"), "updates:\n  # frip:begin tooling/dependabot\n  # frip:end tooling/dependabot\n")
	gitT(t, e.inst, "add", ".")
	gitT(t, e.inst, "commit", "-q", "-m", "dependabot")
	out, err := e.run(t, nil, e.inst)
	if err != nil {
		t.Fatal(err)
	}
	wantLines(t, out, "a/.: tooling/dependabot: worked out again", "+  - package-ecosystem: gomod")
}

func TestUpdate_hereAndAllTogether(t *testing.T) {
	e := newUpdateEnv(t)
	if _, err := e.run(t, nil, e.inst, "--here", "--all"); err == nil {
		t.Error("--here with --all succeeded")
	}
}

func TestTerminalConfirmer(t *testing.T) {
	var out bytes.Buffer
	for in, want := range map[string]bool{"y\n": true, "yes\n": true, "n\n": false, "\n": false, "": false, "maybe\ny\n": true} {
		out.Reset()
		got, err := newTerminalConfirmer(strings.NewReader(in), &out).Confirm("go? ")
		if err != nil || got != want {
			t.Errorf("Confirm(%q) = %v, %v, want %v", in, got, err, want)
		}
	}
}
