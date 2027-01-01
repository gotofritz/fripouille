package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func runStatus(t *testing.T, cwd string, args ...string) (stdout, stderr string, err error) {
	t.Helper()
	cmd := newStatusCmd(func() (string, error) { return cwd, nil })
	var out, errOut bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(&errOut)
	cmd.SetArgs(args)
	err = cmd.Execute()
	return out.String(), errOut.String(), err
}

// instanceRepo makes a committed go cli instance at dir with a Makefile.
func instanceRepo(t *testing.T, dir, makefile string) {
	t.Helper()
	writeFile(t, filepath.Join(dir, ".fripouille.yml"), "components: {}\n")
	writeFile(t, filepath.Join(dir, "Makefile"), makefile)
	cleanRepo(t, dir)
}

func TestStatus(t *testing.T) {
	e := newEnv(t)
	instanceRepo(t, filepath.Join(e.root, "api"), "test:\n\tgo test ./...\ntest:\n\techo again\n")
	instanceRepo(t, filepath.Join(e.root, "worker"), "test:\n\tgo test ./...\n")
	cleanRepo(t, filepath.Join(e.root, "fresh"))
	before := tree(t, e.root)
	hubBefore, _ := os.ReadFile(e.hubPath)

	stdout, stderr, err := runStatus(t, e.root, "--root", e.root)
	if err != nil {
		t.Fatalf("status error = %v", err)
	}
	for _, want := range []string{"status_at:", "strands:\n  - agents\n  - docs\n  - github\n  - make", "  api:", "  worker:", "new:\n  fresh: ", "issues:"} {
		if !strings.Contains(stdout, want) {
			t.Errorf("stdout lacks %q:\n%s", want, stdout)
		}
	}
	for _, unwanted := range []string{"      go:", "fingerprint", "last_commit"} {
		if strings.Contains(stdout, unwanted) {
			t.Errorf("the summary holds %q:\n%s", unwanted, stdout)
		}
	}
	verbose, _, err := runStatus(t, e.root, "--root", e.root, "--verbose")
	if err != nil {
		t.Fatalf("status --verbose error = %v", err)
	}
	for _, want := range []string{"      go:", "fingerprint:", "last_commit:", "new:\n  fresh: "} {
		if !strings.Contains(verbose, want) {
			t.Errorf("verbose lacks %q:\n%s", want, verbose)
		}
	}
	if !strings.Contains(stderr, "warning: api/.: target test is defined in Makefile and Makefile") {
		t.Errorf("stderr lacks the duplicate target warning:\n%s", stderr)
	}
	hubAfter, _ := os.ReadFile(e.hubPath)
	if !reflect.DeepEqual(before, tree(t, e.root)) || !bytes.Equal(hubBefore, hubAfter) {
		t.Error("status wrote files")
	}

	e.editHub(t, "root: "+filepath.ToSlash(e.root)+"\n")
	stdout, _, err = runStatus(t, filepath.Join(e.root, "worker", "sub"), "--make", "--format", "json")
	if err != nil {
		t.Fatalf("status --make --format json error = %v", err)
	}
	var doc struct {
		Root       string         `json:"root"`
		Strands    []string       `json:"strands"`
		ByInstance map[string]any `json:"by_instance"`
	}
	if err := json.Unmarshal([]byte(stdout), &doc); err != nil {
		t.Fatalf("stdout is not JSON: %v", err)
	}
	if len(doc.ByInstance) != 1 || doc.ByInstance["worker"] == nil {
		t.Errorf("inside worker: instances = %v", doc.ByInstance)
	}
}

func TestStatus_agentsOnly(t *testing.T) {
	e := newEnv(t)
	instanceRepo(t, filepath.Join(e.root, "api"), "test:\n\tgo test ./...\n")
	stdout, _, err := runStatus(t, e.root, "--root", e.root, "--agents")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(stdout, "strands:\n  - agents\n") || strings.Contains(stdout, "- make") {
		t.Errorf("stdout = %s, want the agents strand only", stdout)
	}
}

func TestStatus_toolingOnly(t *testing.T) {
	e := newEnv(t)
	instanceRepo(t, filepath.Join(e.root, "api"), "test:\n\tgo test ./...\n")
	stdout, _, err := runStatus(t, e.root, "--root", e.root, "--tooling", "--format", "json")
	if err != nil {
		t.Fatal(err)
	}
	var got struct{ Strands []string }
	if err := json.Unmarshal([]byte(stdout), &got); err != nil || !reflect.DeepEqual(got.Strands, []string{"tooling"}) {
		t.Errorf("strands = %v, %v; want tooling only", got.Strands, err)
	}
}

func TestStatus_errors(t *testing.T) {
	e := newEnv(t)
	for name, args := range map[string][]string{
		"format":   {"--root", e.root, "--format", "xml"},
		"root":     {"--root", filepath.Join(e.root, "missing")},
		"argument": {"extra"},
	} {
		if _, _, err := runStatus(t, e.root, args...); err == nil {
			t.Errorf("%s: want an error", name)
		}
	}
	writeConfigAt(t, "root: ~/work\n")
	if _, _, err := runStatus(t, e.root, "--root", e.root); err == nil {
		t.Error("old config: want an error")
	}
}
