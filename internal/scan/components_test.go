package scan_test

import (
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/gotofritz/fripouille/internal/config"
	"github.com/gotofritz/fripouille/internal/gitx"
	"github.com/gotofritz/fripouille/internal/report"
	"github.com/gotofritz/fripouille/internal/scan"
)

// yarkie makes a repository shaped like the user's yarkie: a Python tool
// and a TypeScript single page app, with a gitignored node_modules.
func yarkie(t *testing.T, dir string) {
	t.Helper()
	write(t, filepath.Join(dir, ".gitignore"), "node_modules/\n")
	write(t, filepath.Join(dir, "tools", "pyproject.toml"), "")
	write(t, filepath.Join(dir, "tools", "uv.lock"), "")
	write(t, filepath.Join(dir, "ui", "package.json"), "{}")
	write(t, filepath.Join(dir, "ui", "tsconfig.json"), "{}")
	write(t, filepath.Join(dir, "ui", "vite.config.ts"), "")
	git(t, dir, "init", "-q")
	git(t, dir, "add", ".")
	git(t, dir, "commit", "-q", "-m", "init")
	write(t, filepath.Join(dir, "ui", "node_modules", "left-pad", "package.json"), "{}")
}

func components(t *testing.T, res scan.Result, project string) map[string]report.Component {
	t.Helper()
	p, ok := res.Report.ByProject[project]
	if !ok {
		t.Fatalf("no project %q in %v", project, res.Report.ByProject)
	}
	return p.Components
}

func TestRun_components(t *testing.T) {
	root := t.TempDir()
	yarkie(t, filepath.Join(root, "yarkie"))
	write(t, filepath.Join(root, "yarkie", "new", "go.mod"), "") // untracked, not ignored

	res := run(t, scan.Options{Root: root, Config: config.Config{MaxDepth: 2}})
	comps := components(t, res, "yarkie")

	want := map[string]report.Component{
		"new":   {Exists: true, Languages: []string{"go"}, Tools: []string{}, Function: "unknown", FunctionDetected: "unknown", Evidence: []string{"new/go.mod"}},
		"tools": {Exists: true, Languages: []string{"python"}, Tools: []string{"uv"}, Function: "unknown", FunctionDetected: "unknown", Evidence: []string{"tools/pyproject.toml", "tools/uv.lock"}},
		"ui":    {Exists: true, Languages: []string{"typescript"}, Tools: []string{}, Function: "spa", FunctionDetected: "spa", Evidence: []string{"ui/package.json", "ui/tsconfig.json", "ui/vite.config.ts"}},
	}
	if !reflect.DeepEqual(comps, want) {
		t.Errorf("components =\n%+v\nwant\n%+v", comps, want)
	}
	if len(res.Warnings) != 0 {
		t.Errorf("warnings = %v", res.Warnings)
	}
}

func TestRun_declaredFunctions(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "yarkie")
	yarkie(t, dir)
	write(t, filepath.Join(dir, ".fripouille.yml"),
		"components:\n  tools: { function: cli }\n  server: { function: rest-server }\n  ui: { function: unknown }\n")

	comps := components(t, run(t, scan.Options{Root: root, Config: config.Config{MaxDepth: 2}}), "yarkie")

	if c := comps["tools"]; c.Function != "cli" || c.FunctionDeclared != "cli" || c.FunctionDetected != "unknown" {
		t.Errorf("tools = %+v, want declared cli over detected unknown", c)
	}
	if c := comps["ui"]; c.Function != "spa" || c.FunctionDeclared != "" {
		t.Errorf("ui = %+v, want detected spa kept (unknown is undecided)", c)
	}
	if c := comps["server"]; c.Exists || c.Function != "rest-server" || c.FunctionDeclared != "rest-server" {
		t.Errorf("server = %+v, want an intended component", c)
	}
}

func TestRun_djangoAppDeclaredAsSomethingElse(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "nutrisho")
	yarkie(t, dir)
	write(t, filepath.Join(dir, "server", "pyproject.toml"), "[project]\n")
	write(t, filepath.Join(dir, "server", "manage.py"), "")
	write(t, filepath.Join(dir, ".fripouille.yml"), "components:\n  server: { function: rest-server }\n")

	res := run(t, scan.Options{Root: root, Config: config.Config{MaxDepth: 2}})

	if c := components(t, res, "nutrisho")["server"]; c.Function != "rest-server" || c.FunctionDetected != "django-app" {
		t.Errorf("server = %+v, want declared rest-server over detected django-app", c)
	}
	if len(res.Warnings) != 0 {
		t.Errorf("warnings = %v", res.Warnings)
	}
}

func TestRun_fastAPIAppDeclared(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "music-tools")
	yarkie(t, dir)
	write(t, filepath.Join(dir, "pyproject.toml"), "[project]\n")
	write(t, filepath.Join(dir, "uv.lock"), "")
	write(t, filepath.Join(dir, ".fripouille.yml"), "components:\n  .: { function: fastapi-app }\n")

	res := run(t, scan.Options{Root: root, Config: config.Config{MaxDepth: 2}})

	if c := components(t, res, "music-tools")["."]; c.Function != "fastapi-app" || c.FunctionDetected != "unknown" {
		t.Errorf("music-tools = %+v, want declared fastapi-app over detected unknown", c)
	}
	if len(res.Warnings) != 0 {
		t.Errorf("warnings = %v", res.Warnings)
	}
}

func TestRun_instanceFileProblems(t *testing.T) {
	root := t.TempDir()
	yarkie(t, filepath.Join(root, "a"))
	write(t, filepath.Join(root, "a", ".fripouille.yml"), "components:\n  ui: { function: webapp }\n  tools: { function: cli }\n")
	yarkie(t, filepath.Join(root, "b"))
	write(t, filepath.Join(root, "b", ".fripouille.yml"), "components: [\n")

	res := run(t, scan.Options{Root: root, Config: config.Config{MaxDepth: 2}})

	if c := components(t, res, "a")["ui"]; c.Function != "spa" {
		t.Errorf("a/ui = %+v, want the detected function", c)
	}
	if c := components(t, res, "a")["tools"]; c.Function != "cli" {
		t.Errorf("a/tools = %+v, want the other declaration kept", c)
	}
	if c := components(t, res, "b")["ui"]; c.Function != "spa" {
		t.Errorf("b/ui = %+v, want detection only", c)
	}
	all := strings.Join(res.Warnings, "\n")
	for _, want := range []string{"a: ", "ui", "webapp", "b: ", ".fripouille.yml"} {
		if !strings.Contains(all, want) {
			t.Errorf("warnings do not mention %q:\n%s", want, all)
		}
	}
}

func TestRun_componentsWithoutGit(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "notes", "main") // found by root_subpath, no .git
	write(t, filepath.Join(dir, "package.json"), "{}")
	write(t, filepath.Join(dir, "node_modules", "left-pad", "package.json"), "{}")
	write(t, filepath.Join(dir, ".hidden", "go.mod"), "")
	write(t, filepath.Join(dir, "lib", ".git", "HEAD"), "") // nested repository
	write(t, filepath.Join(dir, "lib", "Cargo.toml"), "")
	write(t, filepath.Join(dir, "web", "package.json"), "{}")

	res := run(t, scan.Options{Root: root, Config: config.Config{MaxDepth: 2, RootSubpath: "main"}, Ignored: []string{filepath.Join(dir, "web")}})

	comps := components(t, res, "notes")
	if _, ok := comps["."]; !ok || len(comps) != 1 {
		t.Errorf("components = %v, want only .", comps)
	}
}

func TestRun_hiddenAndIgnoredFoldersWithGit(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "a")
	write(t, filepath.Join(dir, "go.mod"), "")
	write(t, filepath.Join(dir, ".github", "x", "package.json"), "{}")
	write(t, filepath.Join(dir, "web", "package.json"), "{}")
	git(t, dir, "init", "-q")
	git(t, dir, "add", ".")
	git(t, dir, "commit", "-q", "-m", "init")

	comps := components(t, run(t, scan.Options{Root: root, Config: config.Config{MaxDepth: 2}, Ignored: []string{filepath.Join(dir, "web")}}), "a")
	if _, ok := comps["."]; !ok || len(comps) != 1 {
		t.Errorf("components = %v, want only .", comps)
	}
}

func TestRun_gitFailureFallsBackToWalk(t *testing.T) {
	root := t.TempDir()
	yarkie(t, filepath.Join(root, "yarkie"))

	res := run(t, scan.Options{Root: root, Config: config.Config{MaxDepth: 2}, Git: &gitx.Runner{Bin: "git", Timeout: time.Nanosecond}})

	if c := components(t, res, "yarkie")["ui"]; c.Function != "spa" {
		t.Errorf("ui = %+v, want components from the walk", c)
	}
	if !strings.Contains(strings.Join(res.Warnings, "\n"), "yarkie") {
		t.Errorf("warnings = %v, want one naming yarkie", res.Warnings)
	}
}

func TestRun_projectWithoutManifest(t *testing.T) {
	root := t.TempDir()
	repo(t, filepath.Join(root, "a"), "")
	if comps := components(t, run(t, scan.Options{Root: root, Config: config.Config{MaxDepth: 2}}), "a"); len(comps) != 0 {
		t.Errorf("components = %v, want none", comps)
	}
}

func TestRun_knownAndNew(t *testing.T) {
	root := t.TempDir()
	repo(t, filepath.Join(root, "a"), "")
	write(t, filepath.Join(root, "a", ".fripouille.yml"), "components: {}\n")
	repo(t, filepath.Join(root, "b"), "")
	repo(t, filepath.Join(root, "c"), "")

	res := run(t, scan.Options{Root: root, Config: config.Config{MaxDepth: 2}, Ignored: []string{filepath.Join(root, "c")}})

	if got := res.Report.ByProject["a"].Status; got != "known" {
		t.Errorf("a status = %q, want known", got)
	}
	if got := res.Report.ByProject["b"].Status; got != "new" {
		t.Errorf("b status = %q, want new", got)
	}
	if _, ok := res.Report.ByProject["c"]; ok {
		t.Error("ignored c is reported")
	}
	for _, s := range res.Report.Skipped {
		if s.Path == "c" {
			t.Error("ignored c is listed as skipped")
		}
	}
}

func TestRun_syncedKeyThatIsNoUnit(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "api")
	write(t, filepath.Join(dir, ".fripouille.yml"), "components:\n  .: { function: library }\nsynced:\n  .:\n    make/go/cli/test: { version: 1, path: Makefile }\n    make/go: { version: 3, path: mk/go.mk }\n")
	write(t, filepath.Join(dir, "go.mod"), "module x\n")
	repo(t, dir, "")
	res := run(t, scan.Options{Root: root, Config: config.Config{MaxDepth: 2}})
	if len(res.Warnings) != 1 || !strings.Contains(res.Warnings[0], "make/go/cli/test") || !strings.Contains(res.Warnings[0], "not a unit") {
		t.Errorf("warnings = %q, want one saying make/go/cli/test is not a unit", res.Warnings)
	}
	if got := components(t, res, "api")["."].Function; got != "library" {
		t.Errorf("function = %q, want the rest of the file used", got)
	}
}

func TestRun_hiddenFolders(t *testing.T) {
	for _, name := range []string{"with git", "without git"} {
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			dir := filepath.Join(root, "a", "main")
			write(t, filepath.Join(dir, "go.mod"), "")
			write(t, filepath.Join(dir, ".github", "workflows", "ci.yml"), "")
			write(t, filepath.Join(dir, ".github", "x", "package.json"), "{}")
			write(t, filepath.Join(dir, ".github", ".cache", "y.yml"), "")
			write(t, filepath.Join(dir, "lib", ".github", "workflows", "ci.yml"), "")
			write(t, filepath.Join(dir, ".agents", "skills", "x", "package.json"), "{}")
			write(t, filepath.Join(dir, ".claude", ".x", "y.md"), "")
			write(t, filepath.Join(dir, "lib", ".claude", "settings.json"), "{}")
			if name == "with git" {
				git(t, dir, "init", "-q")
				git(t, dir, "add", ".")
				git(t, dir, "commit", "-q", "-m", "init")
			}
			res := run(t, scan.Options{Root: root, Config: config.Config{MaxDepth: 2, RootSubpath: "main"}})
			if want := []string{".agents/skills/x/package.json", ".claude/.x/y.md", ".github/workflows/ci.yml", ".github/x/package.json", "go.mod"}; !reflect.DeepEqual(res.Files["a"], want) {
				t.Errorf("files = %v, want %v", res.Files["a"], want)
			}
			if comps := components(t, res, "a"); len(comps) != 1 {
				t.Errorf("components = %v, want only .", comps)
			}
		})
	}
}

func TestRun_notNeededKeyThatIsNoUnit(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "api")
	write(t, filepath.Join(dir, ".fripouille.yml"), "components:\n  .: { function: library }\nnot_needed:\n  .: [github/setings, github/settings, make/test, make/deploy]\n")
	write(t, filepath.Join(dir, "go.mod"), "module x\n")
	repo(t, dir, "")
	res := run(t, scan.Options{Root: root, Config: config.Config{MaxDepth: 2}})
	var got []string
	for _, w := range res.Warnings {
		_, w, _ = strings.Cut(w, "not_needed: ")
		got = append(got, w)
	}
	if want := []string{"github/setings is neither a unit nor a required target", "make/deploy is neither a unit nor a required target"}; !reflect.DeepEqual(got, want) {
		t.Errorf("warnings = %q, want them to end in %q", res.Warnings, want)
	}
	if got := components(t, res, "api")["."].Function; got != "library" {
		t.Errorf("function = %q, want the rest of the file used", got)
	}
}
