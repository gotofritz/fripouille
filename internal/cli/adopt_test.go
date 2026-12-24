package cli

import (
	"bytes"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func runAdopt(t *testing.T, cwd string, args ...string) (stderr string, err error) {
	t.Helper()
	cmd := newAdoptCmd(func() (string, error) { return cwd, nil })
	var out, errOut bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(&errOut)
	cmd.SetArgs(args)
	err = cmd.Execute()
	return errOut.String() + out.String(), err
}

func TestAdopt(t *testing.T) {
	e := newEnv(t)
	dir := filepath.Join(e.root, "api")
	instanceRepo(t, dir, "help:\n\t@echo help\ntest:\n\tgo test ./...\nseed-db:\n\tgo run ./seed\n")

	out, err := runAdopt(t, dir, "test")
	if err != nil {
		t.Fatalf("adopt error = %v", err)
	}
	if !strings.Contains(out, "make/go/cli/test") || !strings.Contains(out, "version 1") || !strings.Contains(out, ".fripouille.yml") {
		t.Errorf("output = %q", out)
	}
	e.storeClean(t)
	if h := e.hub(t); h.Units["make/go/cli/test"].Latest() != 1 {
		t.Errorf("hub units = %+v", h.Units)
	}
	status, _ := exec.Command("git", "-C", dir, "status", "--porcelain").Output()
	if strings.TrimSpace(string(status)) != "M .fripouille.yml" {
		t.Errorf("repository status = %q", status)
	}

	out, err = runAdopt(t, dir, "test")
	if err != nil || !strings.Contains(out, "already") {
		t.Errorf("second adopt: %q, %v; want it to say the version is already canonical", out, err)
	}
	if _, err := runAdopt(t, dir, "seed-db"); err == nil || !strings.Contains(err.Error(), "local") {
		t.Errorf("local target: error = %v", err)
	}
	if _, err := runAdopt(t, dir); err == nil {
		t.Error("no target: want an error")
	}
	if _, err := runAdopt(t, dir, "test", "--component", "nope"); err == nil {
		t.Error("unknown component: want an error")
	}
}

func TestAdopt_thenStatus(t *testing.T) {
	e := newEnv(t)
	dir := filepath.Join(e.root, "api")
	instanceRepo(t, dir, "test:\n\tgo test ./...\n")
	if _, err := runAdopt(t, dir, "test"); err != nil {
		t.Fatal(err)
	}
	stdout, _, err := runStatus(t, dir, "--root", e.root)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(stdout, "unit: make/go/cli/test") || !strings.Contains(stdout, "state: current") {
		t.Errorf("status does not show the adopted unit as current:\n%s", stdout)
	}
}
