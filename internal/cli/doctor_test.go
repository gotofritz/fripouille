package cli

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gotofritz/fripouille/internal/gitx"
	"github.com/gotofritz/fripouille/internal/hub"
	"github.com/gotofritz/fripouille/internal/store"
)

func runDoctor(t *testing.T) (string, error) {
	t.Helper()
	cmd := New()
	var out, errOut bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(&errOut)
	cmd.SetArgs([]string{"doctor"})
	err := cmd.Execute()
	return out.String(), err
}

func makeStore(t *testing.T, dir, root string) {
	t.Helper()
	if err := store.Open(dir, gitx.NewRunner()).Create(context.Background(), hub.Hub{Root: root}); err != nil {
		t.Fatal(err)
	}
}

func writeConfig(t *testing.T, e initEnv, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(e.configFile()), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(e.configFile(), []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
}

func wantLines(t *testing.T, out string, want ...string) {
	t.Helper()
	for _, w := range want {
		if !strings.Contains(out, w) {
			t.Errorf("output lacks %q:\n%s", w, out)
		}
	}
}

func TestDoctor_setUpMachine(t *testing.T) {
	e := newInitEnv(t)
	makeStore(t, e.defaultStore(), "~/work")
	out, err := runDoctor(t)
	if err != nil {
		t.Fatalf("doctor: %v", err)
	}
	wantLines(t, out,
		"config:  none (defaults)\n",
		"store:   ~/.local/share/fripouille\n",
		"root:    ~/work\n",
		"strands: agents, docs, github, make, tooling\n",
	)
}

func TestDoctor_movedStore(t *testing.T) {
	e := newInitEnv(t)
	writeConfig(t, e, "store: ~/sync/frip\n")
	makeStore(t, filepath.Join(e.home, "sync", "frip"), "~/work")
	out, err := runDoctor(t)
	if err != nil {
		t.Fatalf("doctor: %v", err)
	}
	wantLines(t, out, "config:  ~/.config/fripouille/fripouille.yml\n", "store:   ~/sync/frip\n")
}

func TestDoctor_notInitialised(t *testing.T) {
	e := newInitEnv(t)
	out, err := runDoctor(t)
	if err == nil {
		t.Error("doctor without a store succeeded, want a non-zero exit")
	}
	if err != nil && strings.Contains(err.Error(), "no frip store at") {
		t.Errorf("got the store-required error %v, want doctor's report", err)
	}
	wantLines(t, out,
		"store:   no store at ~/.local/share/fripouille: run frip init\n",
		"root:    unknown (no store)\n",
		"strands: agents, docs, github, make, tooling\n",
	)
	if _, statErr := os.Stat(e.data); !os.IsNotExist(statErr) {
		t.Errorf("doctor created %s", e.data)
	}
}

func TestDoctor_oldRootSetting(t *testing.T) {
	e := newInitEnv(t)
	writeConfig(t, e, "root: ~/work\nstore: ~/sync/frip\n")
	makeStore(t, filepath.Join(e.home, "sync", "frip"), "~/work")
	out, err := runDoctor(t)
	if err == nil {
		t.Error("doctor with an old root setting succeeded, want a non-zero exit")
	}
	wantLines(t, out, "config:  ", "frip init", "store:   ~/sync/frip\n", "root:    ~/work\n")
	if !strings.Contains(strings.SplitN(out, "\n", 2)[0], "root") {
		t.Errorf("config line does not name the old root setting:\n%s", out)
	}
}

func TestDoctor_badConfig(t *testing.T) {
	e := newInitEnv(t)
	writeConfig(t, e, "max_depth: [\n")
	out, err := runDoctor(t)
	if err == nil {
		t.Error("doctor with a broken config succeeded, want a non-zero exit")
	}
	wantLines(t, out, "config:  ", "store:   ", "root:    ", "strands: agents, docs, github, make, tooling\n")
}
