package strand_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"
)

// What the shared files run, tried with stand-ins for the tools they call.

func needsBash(t *testing.T) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("the script runs on Linux and macOS")
	}
}

func script(t *testing.T, name, text string) {
	t.Helper()
	if err := os.WriteFile(name, []byte(text), 0o700); err != nil { //nolint:gosec // a script to run
		t.Fatal(err)
	}
}

func sh(t *testing.T, dir, path string, args ...string) (string, error) {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), "bash", args...) //nolint:gosec // the test's own arguments
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "PATH="+path+string(os.PathListSeparator)+os.Getenv("PATH"))
	out, err := cmd.CombinedOutput()
	return string(out), err
}

func TestGoAudit(t *testing.T) {
	needsBash(t)
	audit, err := filepath.Abs("../../mk/go/audit.sh")
	if err != nil {
		t.Fatal(err)
	}
	const (
		config   = `{"config":{"scanner_name":"govulncheck"}}` + "\n"
		imported = `{"finding":{"osv":"GO-1","fixed_version":"v0.2.0","trace":[{"module":"example.com/a","version":"v0.1.0"}]}}` + "\n"
		called   = `{"finding":{"osv":"GO-2","fixed_version":"v0.2.0","trace":[{"module":"example.com/b","version":"v0.1.0","function":"Do"}]}}` + "\n"
		unfixed  = `{"finding":{"osv":"GO-4","trace":[{"module":"example.com/d","version":"v0.1.0","function":"Do"}]}}` + "\n"
		std      = `{"finding":{"osv":"GO-3","fixed_version":"v1.99.0","trace":[{"module":"stdlib","version":"v1.98.0","function":"Do"}]}}` + "\n"
	)
	for name, tt := range map[string]struct {
		output, exit string
		fails        bool
		want         string
	}{
		"nothing":          {config, "0", false, "No vulnerable dependency is called"},
		"not called":       {config + imported, "0", false, "No vulnerable dependency is called"},
		"called":           {config + called + called, "0", true, "GO-2: example.com/b v0.1.0, fixed in v0.2.0"},
		"no fix":           {config + unfixed, "0", true, "GO-4: example.com/d v0.1.0, no fix yet"},
		"standard library": {config + std, "0", false, "GO-3"},
		"scan fails":       {"", "1", true, "govulncheck failed"},
		"no answer":        {"", "0", true, "govulncheck failed"},
	} {
		t.Run(name, func(t *testing.T) {
			bin := t.TempDir()
			script(t, filepath.Join(bin, "go"), "#!/bin/sh\ncat <<'EOF'\n"+tt.output+"EOF\nexit "+tt.exit+"\n")
			out, err := sh(t, t.TempDir(), bin, audit)
			if (err != nil) != tt.fails || !strings.Contains(out, tt.want) {
				t.Errorf("error = %v, output = %s\nwant it to fail: %v, and %q", err, out, tt.fails, tt.want)
			}
		})
	}
}

// auditStep is the text of the workflow's last step.
func auditStep(t *testing.T, file string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("../../.github/workflows", file)) //nolint:gosec // a file of this repository
	if err != nil {
		t.Fatal(err)
	}
	var w struct {
		Jobs map[string]struct {
			Steps []struct{ Run string }
		}
	}
	if err := yaml.Unmarshal(data, &w); err != nil {
		t.Fatal(err)
	}
	for _, j := range w.Jobs {
		return j.Steps[len(j.Steps)-1].Run
	}
	t.Fatal("no job")
	return ""
}

func TestGoAuditWorkflow(t *testing.T) {
	needsBash(t)
	run := auditStep(t, "audit-go.yml")
	repo := t.TempDir()
	put := func(name, text string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(filepath.Join(repo, name)), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(repo, name), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if out, err := sh(t, repo, "", "-c", "git init -q"); err != nil {
		t.Fatal(out)
	}
	if out, err := sh(t, repo, "", "-e", "-c", run); err == nil {
		t.Errorf("a repository with no module passes: %s", out)
	}
	put("not-tracked/go.mod", "")
	put(".gitignore", "not-tracked/\n")
	for dir, recipe := range map[string]string{"a": "exit 1", "b/c": "echo audited"} {
		put(dir+"/go.mod", "")
		put(dir+"/Makefile", "audit:\n\t@"+recipe+" in "+dir+"\n")
	}
	put("a/Makefile", "audit:\n\t@exit 1\n")
	if out, err := sh(t, repo, "", "-c", "git add ."); err != nil {
		t.Fatal(out)
	}
	out, err := sh(t, repo, "", "-e", "-c", run)
	if err == nil || !strings.Contains(out, "audited in b/c") || !strings.Contains(out, "::error::make audit failed in a\n") || strings.Contains(out, "not-tracked") {
		t.Errorf("error = %v, output = %s", err, out)
	}
	put("a/Makefile", "audit:\n\t@echo fine\n")
	if out, err := sh(t, repo, "", "-e", "-c", run); err != nil {
		t.Errorf("both pass: %v, %s", err, out)
	}
}
