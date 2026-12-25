package cli

import (
	"bytes"
	"os"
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

// includeRepo makes a committed instance with mk/go.mk at dir.
func includeRepo(t *testing.T, dir string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Join(dir, "mk"), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "mk", "go.mk"), []byte("test:\n\tgo test ./...\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	instanceRepo(t, dir, "include mk/go.mk\nseed-db:\n\tgo run ./seed\n")
}

func TestAdopt(t *testing.T) {
	e := newEnv(t)
	dir := filepath.Join(e.root, "api")
	includeRepo(t, dir)

	out, err := runAdopt(t, dir, "make", "go")
	if err != nil {
		t.Fatalf("adopt error = %v", err)
	}
	if !strings.Contains(out, "make/go") || !strings.Contains(out, "version 1") || !strings.Contains(out, ".fripouille.yml") {
		t.Errorf("output = %q", out)
	}
	e.storeClean(t)
	if h := e.hub(t); h.Units["make/go"].Latest() != 1 {
		t.Errorf("hub units = %+v", h.Units)
	}
	status, _ := exec.Command("git", "-C", dir, "status", "--porcelain").Output()
	if strings.TrimSpace(string(status)) != "M .fripouille.yml" {
		t.Errorf("repository status = %q", status)
	}

	out, err = runAdopt(t, dir, "make", "go")
	if err != nil || !strings.Contains(out, "already") {
		t.Errorf("second adopt: %q, %v; want it to say the version is already canonical", out, err)
	}
	if _, err := runAdopt(t, dir, "make", "seed-db"); err == nil || !strings.Contains(err.Error(), "not a shared include") {
		t.Errorf("local target: error = %v", err)
	}
	for _, args := range [][]string{nil, {"test"}, {"make", "go", "lint"}} {
		if _, err := runAdopt(t, dir, args...); err == nil {
			t.Errorf("adopt %v: want an error", args)
		}
	}
	if _, err := runAdopt(t, dir, "skill", "go"); err == nil || !strings.Contains(err.Error(), "skill") || !strings.Contains(err.Error(), "make") {
		t.Errorf("unknown strand: error = %v, want one naming skill and make", err)
	}
	if _, err := runAdopt(t, dir, "make", "go", "--component", "nope"); err == nil {
		t.Error("unknown component: want an error")
	}
}

func TestAdopt_thenStatus(t *testing.T) {
	e := newEnv(t)
	dir := filepath.Join(e.root, "api")
	includeRepo(t, dir)
	if _, err := runAdopt(t, dir, "make", "go"); err != nil {
		t.Fatal(err)
	}
	stdout, _, err := runStatus(t, dir, "--root", e.root, "--verbose")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(stdout, "unit: make/go") || !strings.Contains(stdout, "state: current") {
		t.Errorf("status does not show the adopted unit as current:\n%s", stdout)
	}
}

func TestAdopt_githubSettings(t *testing.T) {
	e := newEnv(t)
	dir := filepath.Join(e.root, "api")
	for p, c := range map[string]string{"modules/repository/main.tf": "resource {}\n", "versions.tf": "terraform {}\n", "main.tf": "module {}\n"} {
		writeFile(t, filepath.Join(dir, "infra", p), c)
	}
	writeFile(t, filepath.Join(dir, ".github", "workflows", "terraform.yml"), "name: Terraform\n")
	instanceRepo(t, dir, "")
	out, err := runAdopt(t, filepath.Join(dir, "infra"), "github", "settings")
	if err != nil || !strings.Contains(out, "adopted github/settings from api/. as version 1") {
		t.Fatalf("adopt = %q, %v", out, err)
	}
	stdout, _, err := runStatus(t, dir, "--root", e.root, "--github", "--verbose")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(stdout, "strands:\n  - github\nby_instance") || !strings.Contains(stdout, "unit: github/settings") || !strings.Contains(stdout, "state: current") {
		t.Errorf("status --github does not show the adopted unit as current:\n%s", stdout)
	}
}
