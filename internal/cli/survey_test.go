package cli_test

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gotofritz/fripouille/internal/cli"
)

// surveyTree makes a root with one git repo at a/ and a folder named
// notes/main without .git (which produces a warning).
func surveyTree(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	repoDir := filepath.Join(root, "a")
	if err := os.MkdirAll(repoDir, 0o755); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("git", "-C", repoDir, "init", "-q")
	cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL="+os.DevNull, "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_COUNT=0")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git init: %v\n%s", err, out)
	}
	return root
}

func runCLI(t *testing.T, args ...string) (stdout, stderr string, err error) {
	t.Helper()
	t.Setenv("XDG_CONFIG_HOME", t.TempDir()) // never read the real config
	var out, errOut bytes.Buffer
	cmd := cli.New()
	cmd.SetOut(&out)
	cmd.SetErr(&errOut)
	cmd.SetArgs(args)
	err = cmd.Execute()
	return out.String(), errOut.String(), err
}

func TestSurvey_yamlByDefault(t *testing.T) {
	root := surveyTree(t)
	stdout, _, err := runCLI(t, "survey", "--root", root)
	if err != nil {
		t.Fatalf("survey error = %v", err)
	}
	for _, want := range []string{"surveyed_at:", "root: " + root, "by_project:", "  a:"} {
		if !strings.Contains(stdout, want) {
			t.Errorf("stdout lacks %q:\n%s", want, stdout)
		}
	}
}

func TestSurvey_json(t *testing.T) {
	stdout, _, err := runCLI(t, "survey", "--root", surveyTree(t), "--format", "json")
	if err != nil {
		t.Fatalf("survey error = %v", err)
	}
	var doc map[string]any
	if err := json.Unmarshal([]byte(stdout), &doc); err != nil {
		t.Fatalf("stdout is not JSON: %v\n%s", err, stdout)
	}
	if _, ok := doc["by_project"]; !ok {
		t.Error("JSON has no by_project")
	}
}

func TestSurvey_defaultRootIsWorkingDirectory(t *testing.T) {
	root := surveyTree(t)
	t.Chdir(root)
	stdout, _, err := runCLI(t, "survey")
	if err != nil {
		t.Fatalf("survey error = %v", err)
	}
	if !strings.Contains(stdout, "  a:") {
		t.Errorf("stdout lacks project a:\n%s", stdout)
	}
}

func TestSurvey_warningsGoToStderr(t *testing.T) {
	root := surveyTree(t)
	cfg := filepath.Join(t.TempDir(), "frip.yml")
	if err := os.WriteFile(cfg, []byte("survey:\n  root_subpath: main\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, "notes", "main"), 0o755); err != nil {
		t.Fatal(err)
	}
	stdout, stderr, err := runCLI(t, "survey", "--root", root, "--config", cfg)
	if err != nil {
		t.Fatalf("survey error = %v", err)
	}
	if !strings.Contains(stderr, "notes/main") {
		t.Errorf("stderr lacks the notes/main warning: %q", stderr)
	}
	if strings.Contains(stdout, "has no .git") {
		t.Errorf("stdout contains a warning:\n%s", stdout)
	}
}

func TestSurvey_defaultConfigIsRead(t *testing.T) {
	root := surveyTree(t)
	xdg := t.TempDir()
	if err := os.MkdirAll(filepath.Join(xdg, "fripouille"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(xdg, "fripouille", "fripouille.yml"), []byte("survey:\n  ignore: [a]\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	t.Setenv("XDG_CONFIG_HOME", xdg)
	cmd := cli.New()
	cmd.SetOut(&out)
	cmd.SetErr(&bytes.Buffer{})
	cmd.SetArgs([]string{"survey", "--root", root})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("survey error = %v", err)
	}
	if strings.Contains(out.String(), "  a:") {
		t.Errorf("project a was not ignored by the default config:\n%s", out.String())
	}
}

func TestSurvey_errors(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "nope")
	tests := []struct {
		name string
		args []string
		want string
	}{
		{name: "unknown format", args: []string{"survey", "--format", "xml"}, want: "yaml or json"},
		{name: "root does not exist", args: []string{"survey", "--root", missing}, want: missing},
		{name: "explicit config missing", args: []string{"survey", "--config", missing}, want: missing},
		{name: "no positional arguments", args: []string{"survey", "x"}, want: "unknown command"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stdout, stderr, err := runCLI(t, tt.args...)
			if err == nil {
				t.Fatal("survey error = nil, want an error")
			}
			if !strings.Contains(err.Error()+stderr, tt.want) {
				t.Errorf("error %q / stderr %q lacks %q", err, stderr, tt.want)
			}
			if stdout != "" && !strings.Contains(stdout, "Usage") {
				t.Errorf("stdout = %q, want no report", stdout)
			}
		})
	}
}

func TestExecute_surveyFailureExitCode(t *testing.T) {
	saved := os.Args
	t.Cleanup(func() { os.Args = saved })
	os.Args = []string{"frip", "survey", "--format", "xml"}
	if got := cli.Execute(); got != 1 {
		t.Errorf("Execute() = %d, want 1", got)
	}
}

func writeConfig(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "frip.yml")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestSurvey_rootFromConfig(t *testing.T) {
	root := surveyTree(t)
	cfg := writeConfig(t, "survey:\n  root: "+filepath.ToSlash(root)+"\n")
	t.Chdir(t.TempDir()) // somewhere else
	stdout, _, err := runCLI(t, "survey", "--config", cfg)
	if err != nil {
		t.Fatalf("survey error = %v", err)
	}
	if !strings.Contains(stdout, "root: "+root) || !strings.Contains(stdout, "  a:") {
		t.Errorf("survey did not use the config root %s:\n%s", root, stdout)
	}
}

func TestSurvey_flagOverridesConfigRoot(t *testing.T) {
	configRoot := surveyTree(t)
	flagRoot := t.TempDir()
	cfg := writeConfig(t, "survey:\n  root: "+filepath.ToSlash(configRoot)+"\n")
	stdout, _, err := runCLI(t, "survey", "--config", cfg, "--root", flagRoot)
	if err != nil {
		t.Fatalf("survey error = %v", err)
	}
	if !strings.Contains(stdout, "root: "+flagRoot) {
		t.Errorf("--root did not override the config root:\n%s", stdout)
	}
}
