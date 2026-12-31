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

// workflow is one whose scripts these tests run in repositories of their own.
type workflow struct {
	Name        string
	Permissions map[string]string
	Jobs        map[string]struct {
		Name, If string
		Needs    any
		Steps    []struct{ Name, Run string }
	}
}

func readCIGo(t *testing.T) workflow {
	t.Helper()
	return readScripts(t, "ci-go.yml", "yq")
}

// readScripts reads a workflow whose scripts need the tools.
func readScripts(t *testing.T, file string, tools ...string) workflow {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("the scripts run on Linux")
	}
	for _, tool := range append(tools, "bash", "git") {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skipf("the scripts need %s", tool)
		}
	}
	data, err := os.ReadFile("../../.github/workflows/" + file)
	if err != nil {
		t.Fatal(err)
	}
	var w workflow
	if err := yaml.Unmarshal(data, &w); err != nil {
		t.Fatal(err)
	}
	return w
}

// run runs a step in dir as GitHub does, and returns what it printed, what it
// set as outputs, and whether it passed.
func (w workflow) run(t *testing.T, dir, job, step string, env ...string) (printed, outputs string, ok bool) {
	t.Helper()
	for _, s := range w.Jobs[job].Steps {
		if s.Name != step {
			continue
		}
		file := filepath.Join(t.TempDir(), "outputs")
		cmd := exec.Command("bash", "-e", "-c", s.Run)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), append(env, "GITHUB_OUTPUT="+file)...)
		out, err := cmd.CombinedOutput()
		set, _ := os.ReadFile(file)
		return string(out), string(set), err == nil
	}
	t.Fatalf("%s has no step %q", job, step)
	return "", "", false
}

// commit makes a repository in a new folder with two commits: an empty one,
// and one with the files.
func commit(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	run := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-c", "user.name=t", "-c", "user.email=t@example.com", "-c", "commit.gpgsign=false"}, args...)...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	run("init", "-q")
	run("commit", "-q", "--allow-empty", "-m", "base")
	for name, text := range files {
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	run("add", "-A")
	run("commit", "-q", "--allow-empty", "-m", "files")
	return dir
}

func TestCIGo_systems(t *testing.T) {
	w := readCIGo(t)
	const step = "Find the projects and the systems they are released for"
	for name, tt := range map[string]struct {
		files map[string]string
		want  []string
	}{
		"three systems": {
			map[string]string{"go.mod": "", ".goreleaser.yml": "builds: [{goos: [linux, darwin, windows]}]"},
			[]string{"folder=.\n", "release=.goreleaser.yml\n", "systems=darwin linux windows\n"},
		},
		"macOS only": {
			map[string]string{"go.mod": "", ".goreleaser.yaml": "builds: [{goos: [darwin]}]"},
			[]string{"release=.goreleaser.yaml\n", "systems=darwin\n"},
		},
		"none named": {
			map[string]string{"go.mod": "", ".goreleaser.yml": "builds: [{id: a}]"},
			[]string{"systems=darwin linux windows\n"},
		},
		"no builds": {
			map[string]string{"go.mod": "", ".goreleaser.yml": "version: 2"},
			[]string{"systems=darwin linux windows\n"},
		},
		"not released, in a folder": {
			map[string]string{"tools/go.mod": ""},
			[]string{"folder=tools\n", "release=\n", "systems=linux\n"},
		},
	} {
		printed, outputs, ok := w.run(t, commit(t, tt.files), "plan", step)
		if !ok {
			t.Errorf("%s: failed: %s", name, printed)
		}
		for _, want := range tt.want {
			if !strings.Contains(outputs, want) {
				t.Errorf("%s: outputs = %q, want %q in them", name, outputs, want)
			}
		}
	}
	if printed, _, ok := w.run(t, commit(t, map[string]string{"main.py": ""}), "plan", step); ok || !strings.Contains(printed, "no go.mod") {
		t.Errorf("nothing to check: passed = %v, printed %q", ok, printed)
	}
}

func TestCIGo_skips(t *testing.T) {
	w := readCIGo(t)
	const script = ".github/scripts/code-changed.sh"
	for name, tt := range map[string]struct {
		event, script, want string
	}{
		"only documents":   {"pull_request", `[ "$2" = go ] && git cat-file -e "$1^{commit}" && echo code=false`, "code=false\n"},
		"code":             {"pull_request", "echo code=true", "code=true\n"},
		"push":             {"push", "echo code=false", "code=true\n"},
		"no script":        {"pull_request", "", "code=true\n"},
		"failing script":   {"pull_request", "echo code=true; exit 1", ""},
		"script says else": {"pull_request", "echo no", ""},
	} {
		files := map[string]string{"go.mod": ""}
		if tt.script != "" {
			files[script] = tt.script
		}
		printed, outputs, ok := w.run(t, commit(t, files), "plan", "Look for changes the checks read", "GITHUB_EVENT_NAME="+tt.event)
		if outputs != tt.want || ok != (tt.want != "") {
			t.Errorf("%s: outputs = %q, passed = %v, want %q\n%s", name, outputs, ok, tt.want, printed)
		}
	}
}

func TestCIGo_checksEveryProject(t *testing.T) {
	w := readCIGo(t)
	files := map[string]string{
		"tools/go.mod": "module a\n\ngo 1.21\n", "tools/Makefile": "qa:\n\t@echo checked a\n",
		"api/go.mod": "module b\n\ngo 1.21\n", "api/Makefile": "qa:\n\t@echo checked b\n",
	}
	printed, _, ok := w.run(t, commit(t, files), "qa", "Check every project")
	if !ok || !strings.Contains(printed, "checked a") || !strings.Contains(printed, "checked b") {
		t.Errorf("passed = %v, printed %q", ok, printed)
	}
	files["api/Makefile"] = "qa:\n\t@exit 1\n"
	if printed, _, ok := w.run(t, commit(t, files), "qa", "Check every project"); ok {
		t.Errorf("one project fails, and the step passes: %s", printed)
	}
	dir := commit(t, files)
	if err := os.WriteFile(filepath.Join(dir, "api/go.mod"), []byte("module c\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if printed, _, ok := w.run(t, dir, "qa", "No file changed"); ok || !strings.Contains(printed, "api/go.mod") {
		t.Errorf("a changed file: passed = %v, printed %q", ok, printed)
	}
}

func TestCIGo_lastCheck(t *testing.T) {
	w := readCIGo(t)
	last := w.Jobs["passed"]
	if w.Name != "CI" || last.Name != "Go checks" || last.If != "always()" || len(w.Permissions) != 1 || w.Permissions["contents"] != "read" {
		t.Errorf("name = %q, last job = %+v, permissions = %v", w.Name, last, w.Permissions)
	}
	if needs, _ := last.Needs.([]any); len(needs) != len(w.Jobs)-1 {
		t.Errorf("the last job waits for %v, of %d jobs", needs, len(w.Jobs))
	}
	for results, want := range map[string]bool{
		"success success skipped": true, "success cancelled success": false, "success failure": false,
	} {
		if _, _, ok := w.run(t, t.TempDir(), "passed", "Every job passed or was skipped", "RESULTS="+results); ok != want {
			t.Errorf("%s: passed = %v, want %v", results, ok, want)
		}
	}
}

func TestAutoRelease_waitsForEveryCI(t *testing.T) {
	w := readScripts(t, "auto-release.yml", "jq")
	if got := w.Jobs["auto-release"].If; got != "needs.ready.outputs.passed == 'true'" {
		t.Errorf("the release starts when %q", got)
	}
	bin := t.TempDir()
	gh := "#!/usr/bin/env bash\nwhile [ \"$1\" != --jq ]; do shift; done\njq -r \"$2\" <<<\"$RUNS\"\n"
	if err := os.WriteFile(filepath.Join(bin, "gh"), []byte(gh), 0o700); err != nil { //nolint:gosec // a program, to be run
		t.Fatal(err)
	}
	const passed, running, failed = `{"name":"CI","conclusion":"success"}`, `{"name":"CI","conclusion":null}`, `{"name":"CI","conclusion":"failure"}`
	for runs, want := range map[string]string{
		passed:                 "passed=true\n",
		passed + "," + passed:  "passed=true\n",
		passed + "," + running: "passed=false\n",
		failed + "," + passed:  "passed=false\n",
		passed + `,{"name":"Python audit","conclusion":"failure"}`: "passed=true\n",
	} {
		_, outputs, ok := w.run(t, bin, "ready", "Look at the commit's runs",
			"PATH="+bin+":"+os.Getenv("PATH"), "GITHUB_REPOSITORY=me/api", "COMMIT=abc", `RUNS={"workflow_runs":[`+runs+`]}`)
		if !ok || outputs != want {
			t.Errorf("%s: outputs = %q, passed = %v, want %q", runs, outputs, ok, want)
		}
	}
}
