package cli_test

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gotofritz/fripouille/internal/cli"
	"github.com/gotofritz/fripouille/internal/gitx"
	"github.com/gotofritz/fripouille/internal/hub"
	"github.com/gotofritz/fripouille/internal/store"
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
	cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL="+os.DevNull, "GIT_CONFIG_NOSYSTEM=1")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git init: %v\n%s", err, out)
	}
	return root
}

// TestMain points the config folder at an empty temp folder and the data
// folder at one holding a new store, so no test reads or writes the real
// config or store. Tests that need a config call writeConfig.
//
// As a fake gh (see fakeGH), the test binary answers and exits instead.
func TestMain(m *testing.M) {
	if answers := os.Getenv("FRIP_FAKE_GH"); answers != "" {
		os.Exit(answerAsGH(answers))
	}
	dir, err := os.MkdirTemp("", "frip-cli-test")
	if err != nil {
		panic(err)
	}
	for k, v := range map[string]string{
		"XDG_CONFIG_HOME":     filepath.Join(dir, "config"),
		"XDG_DATA_HOME":       filepath.Join(dir, "data"),
		"GIT_CONFIG_GLOBAL":   os.DevNull,
		"GIT_CONFIG_NOSYSTEM": "1",
		"GIT_CONFIG_COUNT":    "2",
		// No background maintenance after a commit: it could write under
		// .git while a test compares the tree before and after.
		"GIT_CONFIG_KEY_0":   "maintenance.auto",
		"GIT_CONFIG_VALUE_0": "false",
		"GIT_CONFIG_KEY_1":   "gc.auto",
		"GIT_CONFIG_VALUE_1": "0",
	} {
		if err := os.Setenv(k, v); err != nil {
			panic(err)
		}
	}
	if err := store.Open(filepath.Join(dir, "data", "fripouille"), gitx.NewRunner()).Create(context.Background(), hub.Hub{}); err != nil {
		panic(err)
	}
	code := m.Run()
	_ = os.RemoveAll(dir) //nolint:errcheck // best-effort cleanup of a temp folder
	os.Exit(code)
}

func runCLI(t *testing.T, args ...string) (stdout, stderr string, err error) {
	t.Helper()
	var out, errOut bytes.Buffer
	cmd := cli.New()
	cmd.SetOut(&out)
	cmd.SetErr(&errOut)
	cmd.SetArgs(args)
	err = cmd.Execute()
	return out.String(), errOut.String(), err
}

func TestDiscover_yamlByDefault(t *testing.T) {
	root := surveyTree(t)
	stdout, _, err := runCLI(t, "discover", "--root", root)
	if err != nil {
		t.Fatalf("discover error = %v", err)
	}
	for _, want := range []string{"discovered_at:", "root: " + root, "by_project:", "  a:"} {
		if !strings.Contains(stdout, want) {
			t.Errorf("stdout lacks %q:\n%s", want, stdout)
		}
	}
}

func TestDiscover_json(t *testing.T) {
	stdout, _, err := runCLI(t, "discover", "--root", surveyTree(t), "--format", "json")
	if err != nil {
		t.Fatalf("discover error = %v", err)
	}
	var doc map[string]any
	if err := json.Unmarshal([]byte(stdout), &doc); err != nil {
		t.Fatalf("stdout is not JSON: %v\n%s", err, stdout)
	}
	if _, ok := doc["by_project"]; !ok {
		t.Error("JSON has no by_project")
	}
}

func TestDiscover_defaultRootIsWorkingDirectory(t *testing.T) {
	root := surveyTree(t)
	t.Chdir(root)
	stdout, _, err := runCLI(t, "discover")
	if err != nil {
		t.Fatalf("discover error = %v", err)
	}
	if !strings.Contains(stdout, "  a:") {
		t.Errorf("stdout lacks project a:\n%s", stdout)
	}
}

func TestDiscover_warningsGoToStderr(t *testing.T) {
	root := surveyTree(t)
	writeConfig(t, "root_subpath: main\n")
	if err := os.MkdirAll(filepath.Join(root, "notes", "main"), 0o755); err != nil {
		t.Fatal(err)
	}
	stdout, stderr, err := runCLI(t, "discover", "--root", root)
	if err != nil {
		t.Fatalf("discover error = %v", err)
	}
	if !strings.Contains(stderr, "notes/main") {
		t.Errorf("stderr lacks the notes/main warning: %q", stderr)
	}
	if strings.Contains(stdout, "has no .git") {
		t.Errorf("stdout contains a warning:\n%s", stdout)
	}
}

func TestDiscover_defaultConfigIsRead(t *testing.T) {
	root := surveyTree(t)
	writeConfig(t, "root_subpath: a\n")
	var out bytes.Buffer
	cmd := cli.New()
	cmd.SetOut(&out)
	cmd.SetErr(&bytes.Buffer{})
	cmd.SetArgs([]string{"discover", "--root", root})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("discover error = %v", err)
	}
	if !strings.Contains(out.String(), "path: "+filepath.Join(root, "a")) || !strings.Contains(out.String(), "skipped") {
		t.Errorf("root_subpath from the default config was not used:\n%s", out.String())
	}
}

func TestDiscover_oldIgnoreSettingFails(t *testing.T) {
	writeConfig(t, "ignore: [a]\n")
	_, _, err := runCLI(t, "discover", "--root", surveyTree(t))
	if err == nil || !strings.Contains(err.Error(), "ignored") {
		t.Fatalf("error = %v, want one pointing to the hub's ignored list", err)
	}
}

func TestDiscover_errors(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "nope")
	tests := []struct {
		name string
		args []string
		want string
	}{
		{name: "unknown format", args: []string{"discover", "--format", "xml"}, want: "yaml or json"},
		{name: "root does not exist", args: []string{"discover", "--root", missing}, want: missing},
		{name: "no --config flag", args: []string{"discover", "--config", missing}, want: "unknown flag: --config"},
		{name: "no positional arguments", args: []string{"discover", "x"}, want: "unknown command"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stdout, stderr, err := runCLI(t, tt.args...)
			if err == nil {
				t.Fatal("discover error = nil, want an error")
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
	os.Args = []string{"frip", "discover", "--format", "xml"}
	if got := cli.Execute(); got != 1 {
		t.Errorf("Execute() = %d, want 1", got)
	}
}

// writeConfig gives the test its own config folder holding a
// fripouille.yml with content.
func writeConfig(t *testing.T, content string) {
	t.Helper()
	xdg := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", xdg)
	if err := os.MkdirAll(filepath.Join(xdg, "fripouille"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(xdg, "fripouille", "fripouille.yml"), []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

// writeHub gives the test its own store whose hub has content.
func writeHub(t *testing.T, content string) {
	t.Helper()
	data := t.TempDir()
	t.Setenv("XDG_DATA_HOME", data)
	h, err := hub.Load(writeTemp(t, content))
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Open(filepath.Join(data, "fripouille"), gitx.NewRunner()).Create(context.Background(), h); err != nil {
		t.Fatal(err)
	}
}

func writeTemp(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "hub.yml")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestStoreRequired(t *testing.T) {
	data := t.TempDir()
	t.Setenv("XDG_DATA_HOME", data)
	root := surveyTree(t)
	for _, args := range [][]string{{"discover", "--root", root}, {"status", "--root", root}} {
		stdout, _, err := runCLI(t, args...)
		want := filepath.Join(data, "fripouille")
		if err == nil || !strings.Contains(err.Error(), want) || !strings.Contains(err.Error(), "frip init") {
			t.Errorf("%s: error = %v, want one naming %s and frip init", args[0], err, want)
		}
		if stdout != "" {
			t.Errorf("%s: stdout = %q, want nothing", args[0], stdout)
		}
	}
	if entries, _ := os.ReadDir(data); len(entries) != 0 {
		t.Errorf("files written: %v", entries)
	}
	if _, _, err := runCLI(t, "version"); err != nil {
		t.Errorf("version without a store: %v", err)
	}
}

func TestNoConfigDefaultStore(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir()) // no config file
	writeHub(t, "")
	if _, _, err := runCLI(t, "discover", "--root", surveyTree(t)); err != nil {
		t.Errorf("discover with no config and a default store: %v", err)
	}
}

func TestStoreFromConfig(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "frip-store")
	if err := store.Open(dir, gitx.NewRunner()).Create(context.Background(), hub.Hub{}); err != nil {
		t.Fatal(err)
	}
	t.Setenv("XDG_DATA_HOME", t.TempDir()) // no store there
	writeConfig(t, "store: "+filepath.ToSlash(dir)+"\n")
	if _, _, err := runCLI(t, "discover", "--root", surveyTree(t)); err != nil {
		t.Errorf("discover with the store from config: %v", err)
	}
	writeConfig(t, "store: "+filepath.ToSlash(os.Getenv("XDG_CONFIG_HOME"))+"\n")
	if _, _, err := runCLI(t, "discover", "--root", surveyTree(t)); err == nil || !strings.Contains(err.Error(), "store") {
		t.Errorf("store over the config: error = %v, want one naming store", err)
	}
}

func TestDiscover_rootFromHub(t *testing.T) {
	root := surveyTree(t)
	writeConfig(t, "")
	writeHub(t, "root: "+filepath.ToSlash(root)+"\n")
	t.Chdir(t.TempDir()) // somewhere else
	stdout, _, err := runCLI(t, "discover")
	if err != nil {
		t.Fatalf("discover error = %v", err)
	}
	if !strings.Contains(stdout, "root: "+root) || !strings.Contains(stdout, "  a:") {
		t.Errorf("discover did not use the hub root %s:\n%s", root, stdout)
	}
}

func TestDiscover_flagOverridesHubRoot(t *testing.T) {
	hubRoot := surveyTree(t)
	flagRoot := t.TempDir()
	writeConfig(t, "")
	writeHub(t, "root: "+filepath.ToSlash(hubRoot)+"\n")
	stdout, _, err := runCLI(t, "discover", "--root", flagRoot)
	if err != nil {
		t.Fatalf("discover error = %v", err)
	}
	if !strings.Contains(stdout, "root: "+flagRoot) {
		t.Errorf("--root did not override the hub root:\n%s", stdout)
	}
}

func TestDiscover_oldRootSettingFails(t *testing.T) {
	writeConfig(t, "root: ~/work\n")
	_, _, err := runCLI(t, "discover", "--root", surveyTree(t))
	if err == nil || !strings.Contains(err.Error(), "frip init") {
		t.Fatalf("error = %v, want one pointing to frip init", err)
	}
}

func TestSurveyIsGone(t *testing.T) {
	if _, _, err := runCLI(t, "survey"); err == nil || !strings.Contains(err.Error(), "unknown command") {
		t.Errorf("survey error = %v, want unknown command", err)
	}
}
