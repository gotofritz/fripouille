package cli

import (
	"bytes"
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gotofritz/fripouille/internal/gitx"
	"github.com/gotofritz/fripouille/internal/hub"
	"github.com/gotofritz/fripouille/internal/pulls"
	"github.com/gotofritz/fripouille/internal/store"
)

// runForget runs forget on g. c answers its question; nil is no terminal.
func runForget(t *testing.T, cwd string, g pulls.GitHub, c *confirmAnswers, args ...string) (output string, err error) {
	t.Helper()
	cmd := newForgetCmd(updateDeps{
		confirmer: func(io.Reader, io.Writer) confirmer { return c },
		terminal:  func(io.Reader, io.Writer) bool { return c != nil },
		getwd:     func() (string, error) { return cwd, nil },
		now:       func() time.Time { return time.Date(2026, 12, 26, 12, 0, 0, 0, time.UTC) },
		github:    func() pulls.GitHub { return g },
		sleep:     sleep,
	})
	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	cmd.SetArgs(args)
	err = cmd.Execute()
	return out.String(), err
}

// wantKnown fails the test unless a is in the hub and not ignored, or the
// other way round when known is false.
func (e updateEnv) wantKnown(t *testing.T, known bool) {
	t.Helper()
	h := loadHub(t, e.defaultStore())
	if _, ok := h.Instances["a"]; ok != known || h.IsIgnored(e.inst) == known {
		t.Errorf("a in the hub: %t, ignored: %t; want known = %t", ok, h.IsIgnored(e.inst), known)
	}
}

func TestForget_asks(t *testing.T) {
	file := func(e updateEnv) string { return filepath.Join(e.inst, ".fripouille.yml") }

	e, no := newUpdateEnv(t), &confirmAnswers{}
	if _, err := runForget(t, e.cwd, nil, no, "a"); err != nil {
		t.Error(err)
	}
	e.wantKnown(t, true)
	if len(no.asked) != 1 || !strings.Contains(no.asked[0], file(e)) || !strings.Contains(no.asked[0], "ignore") || !exists(file(e)) {
		t.Errorf("asked %q, want one question that names the file, which stays", no.asked)
	}

	yes := &confirmAnswers{answer: true}
	out, err := runForget(t, filepath.Join(e.inst, "mk"), nil, yes)
	if err != nil {
		t.Fatal(err)
	}
	e.wantKnown(t, false)
	if len(yes.asked) != 1 || exists(file(e)) {
		t.Errorf("asked %q, or the file is still there", yes.asked)
	}
	wantLines(t, out, "forgot a", "commit", "frip discover")
}

func TestForget_withoutTerminal(t *testing.T) {
	e := newUpdateEnv(t)
	if _, err := runForget(t, e.cwd, nil, nil, "a"); err == nil || !strings.Contains(err.Error(), "--yes") {
		t.Errorf("error = %v, want one that names --yes", err)
	}
	e.wantKnown(t, true)
	if _, err := runForget(t, e.cwd, nil, nil, "a", "--yes"); err != nil {
		t.Error(err)
	}
	e.wantKnown(t, false)
}

func TestForget_folderGoneOrNoFile(t *testing.T) {
	e, c := newUpdateEnv(t), &confirmAnswers{answer: true}
	gitT(t, e.inst, "rm", "-q", ".fripouille.yml")
	gitT(t, e.inst, "commit", "-q", "-m", "rm")
	out, err := runForget(t, e.cwd, nil, c, "a")
	if err != nil {
		t.Fatal(err)
	}
	e.wantKnown(t, false)
	if strings.Contains(c.asked[0], "delete") || strings.Contains(out, "deleted") {
		t.Errorf("asked %q and said %q, but there is no file to delete", c.asked, out)
	}

	e, c = newUpdateEnv(t), &confirmAnswers{answer: true}
	if err := os.RemoveAll(e.inst); err != nil {
		t.Fatal(err)
	}
	out, err = runForget(t, e.cwd, nil, c, "a")
	if err != nil {
		t.Fatal(err)
	}
	if h := loadHub(t, e.defaultStore()); len(h.Instances) != 0 || len(h.Ignored) != 0 {
		t.Errorf("hub = %+v", h)
	}
	if !strings.Contains(c.asked[0], "no longer exists") || strings.Contains(out, "frip discover") {
		t.Errorf("asked %q and said %q", c.asked, out)
	}
}

func TestForget_waitingPull(t *testing.T) {
	e := newUpdateEnv(t)
	s := store.Open(e.defaultStore(), gitx.NewRunner())
	h := loadHub(t, e.defaultStore())
	h.Instances["a"] = hub.Instance{Path: e.inst, Pull: pullOf("a")}
	if err := s.Commit(context.Background(), "wait", h, nil); err != nil {
		t.Fatal(err)
	}
	out, err := runForget(t, e.cwd, nil, nil, "a", "--yes")
	if err != nil {
		t.Fatal(err)
	}
	wantLines(t, out, "close "+pullOf("a"))
}

func TestForgetPR_command(t *testing.T) {
	e, c, g := newPullsEnv(t), &confirmAnswers{answer: true}, &fakePulls{}
	out, err := runForget(t, e.cwd, g, c, "a", "--pr")
	if err != nil {
		t.Fatal(err)
	}
	if len(c.asked) != 1 || !strings.Contains(c.asked[0], "me/a") || !strings.Contains(c.asked[0], "pull request") {
		t.Errorf("asked %q", c.asked)
	}
	wantLines(t, out, "opened https://github.com/me/a/pull/7\n    ✅ merges when its checks pass\n", "git pull")
	e.wantKnown(t, false)
	if !exists(filepath.Join(e.inst, ".fripouille.yml")) || len(g.merged) != 1 {
		t.Errorf("the folder changed, or merged = %v", g.merged)
	}

	g = &fakePulls{unchecked: map[string]bool{"me/b": true}}
	out, err = runForget(t, e.cwd, g, nil, "b", "--pr", "--yes")
	if err != nil {
		t.Fatal(err)
	}
	wantLines(t, out, "left open: main requires no checks")
}

func TestForget_notReportedAnyMore(t *testing.T) {
	e := newPullsEnv(t)
	if _, err := runForget(t, e.cwd, &fakePulls{}, nil, "a", "--pr", "--yes"); err != nil {
		t.Fatal(err)
	}
	// Its file is still in the folder, until the user pulls.
	for _, command := range []string{"status", "discover"} {
		stdout, stderr, err := runRoot(t, command, "--root", e.cwd)
		if err != nil {
			t.Fatal(err)
		}
		if out := stdout + stderr; strings.Contains(out, e.inst) || !strings.Contains(out, "b") {
			t.Errorf("%s reports a, or not b:\n%s", command, out)
		}
	}
}

func TestForget_itsVersionsStay(t *testing.T) {
	e := newPullsEnv(t) // the versions of make/go came from a, and b has the first
	if _, err := runForget(t, e.cwd, nil, nil, "a", "--yes"); err != nil {
		t.Fatal(err)
	}
	out, err := e.run(t, nil, filepath.Join(e.cwd, "b"), "--yes")
	if err != nil {
		t.Fatal(err)
	}
	wantLines(t, out, "make/go 1 -> 2")
	if mk, err := os.ReadFile(filepath.Join(e.inst, "mk", "go.mk")); err != nil || string(mk) != updV1 {
		t.Errorf("mk/go.mk of a = %q, %v", mk, err)
	}
}

func runRoot(t *testing.T, args ...string) (stdout, stderr string, err error) {
	t.Helper()
	cmd := New()
	var out, errOut bytes.Buffer
	cmd.SetIn(&bytes.Buffer{})
	cmd.SetOut(&out)
	cmd.SetErr(&errOut)
	cmd.SetArgs(args)
	err = cmd.Execute()
	return out.String(), errOut.String(), err
}
