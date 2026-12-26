package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// fakeGH puts a gh first on PATH that answers from answers, by the part of
// the path after /actions/, and is signed out when it is nil. It is a copy
// of the test binary, so it works on every platform. It returns a file that
// holds a line for each call.
func fakeGH(t *testing.T, answers map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	name := "gh"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	in, err := os.Open(exe)
	if err != nil {
		t.Fatal(err)
	}
	defer in.Close()                                                                  //nolint:errcheck // only read
	out, err := os.OpenFile(filepath.Join(dir, name), os.O_CREATE|os.O_WRONLY, 0o755) //nolint:gosec // it has to be executable
	if err != nil {
		t.Fatal(err)
	}
	if _, err := io.Copy(out, in); err != nil {
		t.Fatal(err)
	}
	if err := out.Close(); err != nil {
		t.Fatal(err)
	}
	data, err := json.Marshal(answers)
	if err != nil {
		t.Fatal(err)
	}
	calls := filepath.Join(dir, "calls")
	t.Setenv("FRIP_FAKE_GH", string(data))
	t.Setenv("FRIP_FAKE_GH_CALLS", calls)
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	return calls
}

func settingsInstance(t *testing.T, root, name string) {
	t.Helper()
	dir := filepath.Join(root, name)
	writeFile(t, filepath.Join(dir, ".fripouille.yml"), "components: {}\n")
	writeFile(t, filepath.Join(dir, "infra", "modules", "repository", "main.tf"), "resource {}\n")
	writeFile(t, filepath.Join(dir, ".github", "workflows", "ci.yml"), "on: pull_request\njobs:\n  qa: {}\n")
	cleanRepo(t, dir)
	gitIn(t, dir, "remote", "add", "origin", "https://github.com/me/"+name+".git")
}

func TestStatus_githubSetup(t *testing.T) {
	e := newEnv(t)
	settingsInstance(t, e.root, "griot")
	calls := fakeGH(t, map[string]string{
		"variables":                    `{"variables":[{"name":"TF_WORKSPACE","value":"my-workspace"},{"name":"TF_CLOUD_ORGANIZATION","value":"my-org"}]}`,
		"secrets":                      `{"secrets":[]}`,
		"workflows/terraform.yml/runs": `{"workflow_runs":[]}`,
		"repos/me/griot":               `{"full_name":"me/griot","default_branch":"main"}`,

		"repos/me/griot/rules/branches/main": `[]`,
		"repos/me/griot/branches/main":       `{"commit":{"sha":"` + commitOf(t, filepath.Join(e.root, "griot"), "HEAD") + `"}}`,
	})
	before := tree(t, e.root)
	for _, args := range [][]string{nil, {"--verbose"}} {
		stdout, stderr, err := runStatus(t, e.root, append(args, "--root", e.root)...)
		if err != nil {
			t.Fatalf("status %v error = %v", args, err)
		}
		if !strings.Contains(stdout, "TF_API_TOKEN") || strings.Contains(stdout, "never_applied") {
			t.Errorf("status %v does not report the missing secrets:\n%s", args, stdout)
		}
		if !strings.Contains(stdout, "ci.yml") || stderr != "" {
			t.Errorf("status %v does not name the workflow that main does not wait for:\n%s%s", args, stdout, stderr)
		}
		if strings.Contains(stdout+stderr, "my-workspace") || strings.Contains(stdout+stderr, "my-org") {
			t.Errorf("status %v shows a variable's value:\n%s%s", args, stdout, stderr)
		}
	}
	if after := tree(t, e.root); fmt.Sprint(before) != fmt.Sprint(after) {
		t.Error("status wrote files")
	}

	if err := os.Remove(calls); err != nil {
		t.Fatalf("gh was not called: %v", err)
	}
	if _, _, err := runStatus(t, e.root, "--make", "--root", e.root); err != nil {
		t.Fatal(err)
	}
	asked, err := os.ReadFile(calls)
	if want := "repos/me/griot\nrepos/me/griot/branches/main\n"; err != nil || string(asked) != want {
		t.Errorf("status --make asked %q, %v, want %q", asked, err, want)
	}
}

func TestStatus_githubSignedOut(t *testing.T) {
	e := newEnv(t)
	settingsInstance(t, e.root, "a")
	settingsInstance(t, e.root, "b")
	fakeGH(t, nil)
	stdout, stderr, err := runStatus(t, e.root, "--verbose", "--root", e.root)
	if err != nil {
		t.Fatalf("status error = %v, want none", err)
	}
	if got := strings.Count(stdout, "state: unchecked"); got != 4 {
		t.Errorf("%d copies and setups are unchecked, want 4:\n%s", got, stdout)
	}
	if want := "warning: a, b not checked with GitHub: gh is not signed in: run gh auth login\n"; stderr != want {
		t.Errorf("stderr = %q, want %q", stderr, want)
	}
}
