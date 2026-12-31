package setup_test

import (
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/gotofritz/fripouille/internal/setup"
)

const (
	sharedRuff = "line-length = 100\n"
	linters    = "version: \"2\"\n"
	extend     = `extend = "ruff.shared.toml"`
	ownRules   = "[lint]\nselect = [\"E\"]\n"
	toolingYml = "components: {}\nsynced:\n  .:\n    tooling/ruff: {version: 1, path: ruff.shared.toml}\n"
)

func (e *env) toolingUnits(t *testing.T) {
	t.Helper()
	e.version(t, "tooling/ruff", 1, map[string]string{"ruff.shared.toml": sharedRuff})
	e.version(t, "tooling/golangci-lint", 1, map[string]string{".golangci.yml": linters})
}

// planTooling is the setup's plan in a repository with files.
func planTooling(t *testing.T, repo string, files map[string]string) (*online, setup.Plan) {
	t.Helper()
	o := newOnline(t)
	o.toolingUnits(t)
	return o, plan(t, o.options(t, "tooling", o.repo(t, repo, files)))
}

func TestMake_toolingComponent(t *testing.T) {
	e := newEnv(t)
	e.toolingUnits(t)
	files := twoComponents()
	files["tools/pyproject.toml"] = "[project]\nname = \"x\"\n"
	dir := e.repo(t, "nutrisho", files)
	head := strings.Fields(git(t, dir, "ls-tree", "-r", "--name-only", "HEAD"))

	p := plan(t, e.options(t, "tooling", filepath.Join(dir, "tools")))
	wants(t, describe(p), "add tooling/ruff version 1 to tools on the new branch frip/setup-tooling-tools", "with a first tools/.coveragerc.toml, tools/.ruff.toml, tools/pytest.toml and tools/ty.toml")
	apply(t, p)
	const branch = "frip/setup-tooling-tools"
	want := append(slices.Clone(head), "tools/.coveragerc.toml", "tools/.ruff.toml", "tools/pytest.toml", "tools/ruff.shared.toml", "tools/ty.toml")
	slices.Sort(want)
	if got := git(t, dir, "ls-tree", "-r", "--name-only", branch); !reflect.DeepEqual(strings.Fields(got), want) {
		t.Errorf("branch has %s, want %v", got, want)
	}
	if got := git(t, dir, "diff", "--name-only", "--diff-filter=M", "HEAD", branch); got != ".fripouille.yml\n" {
		t.Errorf("changed %s", got)
	}
	wants(t, git(t, dir, "show", branch+":.fripouille.yml"), "tooling/ruff: {version: 1, path: tools/ruff.shared.toml}")
	wants(t, git(t, dir, "show", branch+":tools/.ruff.toml"), extend)

	git(t, dir, "merge", "-q", "--ff-only", branch)
	if p := plan(t, e.options(t, "tooling", filepath.Join(dir, "tools"))); len(p.Steps)+len(p.Leave)+len(p.Notes) != 0 {
		t.Errorf("again: %s", describe(p))
	}
}

func TestPull_toolingOwnRuffFile(t *testing.T) {
	o, p := planTooling(t, "crm-jobs", pyRepo(map[string]string{".ruff.toml": ownRules}))
	if pull := open(t, p); pull.LeaveOpen == "" {
		t.Error("the pull request merges by itself")
	}
	if got := o.show(t, "crm-jobs", ".ruff.toml"); got != ownRules {
		t.Errorf(".ruff.toml = %q, want it unchanged", got)
	}
	wants(t, o.show(t, "crm-jobs", "ruff.shared.toml"), sharedRuff)
	wants(t, o.gh.pulls["me/crm-jobs"].Body, ".ruff.toml is yours", "Above the first table", extend, "left for you")
}

func TestPull_toolingHiddenSettings(t *testing.T) {
	o, p := planTooling(t, "music-tools", pyRepo(map[string]string{"pyproject.toml": "[project]\nname = \"x\"\n[tool.ruff]\nline-length = 90\n"}))
	if pull := open(t, p); pull.LeaveOpen == "" {
		t.Error("the pull request merges by itself")
	}
	files := git(t, filepath.Join(o.remotes, "me", "music-tools.git"), "ls-tree", "--name-only", o.gh.pulls["me/music-tools"].Head)
	if slices.Contains(strings.Fields(files), ".ruff.toml") || !strings.Contains(files, "ruff.shared.toml") {
		t.Errorf("the branch has %s", files)
	}
	body := o.gh.pulls["me/music-tools"].Body
	wants(t, body, "Move the [tool.ruff] settings in pyproject.toml to a new .ruff.toml", extend)
	if strings.Contains(body, "is yours, so frip leaves it alone") {
		t.Errorf("the description speaks of a file that is not there:\n%s", body)
	}
}

func TestPull_toolingOwnLinterSettings(t *testing.T) {
	o, p := planTooling(t, "podcast-creator", goRepo(map[string]string{".golangci.yml": "version: \"2\"\n# ours\n"}))
	wants(t, describe(p), "add tooling/golangci-lint version 1", "replacing .golangci.yml")
	if pull := open(t, p); pull.LeaveOpen == "" {
		t.Error("the pull request merges by itself")
	}
	if got := o.show(t, "podcast-creator", ".golangci.yml"); got != linters {
		t.Errorf(".golangci.yml = %q", got)
	}
	wants(t, o.show(t, "podcast-creator", ".fripouille.yml"), "tooling/golangci-lint: {version: 1, path: .golangci.yml}")
}

// The shared file was there, so frip adds no file but says what is missing.
func TestPull_toolingSharedFileThere(t *testing.T) {
	for name, files := range map[string]map[string]string{
		"not recorded": {"ruff.shared.toml": sharedRuff},
		"recorded":     {"ruff.shared.toml": sharedRuff, ".fripouille.yml": toolingYml},
	} {
		t.Run(name, func(t *testing.T) {
			_, p := planTooling(t, "yarkie", pyRepo(files))
			got := describe(p)
			wants(t, got, "There is no .ruff.toml", extend)
			if strings.Contains(got, "a first") {
				t.Errorf("plan = %s", got)
			}
		})
	}
}

func TestMake_toolingOfAnotherLanguage(t *testing.T) {
	e := newEnv(t)
	e.toolingUnits(t)
	opts := e.options(t, "tooling", e.repo(t, "griot", map[string]string{"Cargo.toml": "[package]\nname = \"x\"\n", "src/main.rs": "fn main() {}\n"}))
	if p := plan(t, opts); !strings.HasPrefix(describe(p), "add tooling/dependabot on") || strings.Contains(describe(p), "ruff") {
		t.Errorf("plan = %s", describe(p))
	}
}

const sharedESLint = "export const first = [];\n"

// extensionRepo is a browser extension in the folder extension, with files.
func extensionRepo(files map[string]string) map[string]string {
	out := map[string]string{
		".fripouille.yml":         "components:\n  extension: { function: browser-extension }\n",
		"extension/package.json":  `{"name": "x", "devDependencies": {"eslint": "1"}}` + "\n",
		"extension/tsconfig.json": "{\"extends\": \"./tsconfig.shared.json\"}\n", "extension/wxt.config.ts": "export default {};\n",
	}
	for p, c := range files {
		out["extension/"+p] = c
	}
	return out
}

func (e *env) extensionUnits(t *testing.T) {
	t.Helper()
	e.version(t, "tooling/typescript", 1, map[string]string{"tsconfig.shared.json": "{}\n"})
	e.version(t, "tooling/eslint", 1, map[string]string{"eslint.shared.js": sharedESLint})
	e.version(t, "tooling/browser-extension", 1, map[string]string{
		"eslint.extension.js": "export const extension = [];\n", "vitest.extension.js": "export default {};\n",
		"tests/setup/fake-browser.setup.ts": "// shared\n",
	})
}

func TestMake_toolingNewExtension(t *testing.T) {
	e := newEnv(t)
	e.extensionUnits(t)
	dir := e.repo(t, "nutrisho", extensionRepo(nil))
	p := plan(t, e.options(t, "tooling", filepath.Join(dir, "extension")))
	wants(t, describe(p), "tooling/browser-extension version 1, tooling/eslint version 1 and tooling/typescript version 1", "with a first extension/eslint.config.js and extension/vitest.config.ts",
		"installs nothing", `"type": "module"`, "eslint-config-prettier", "eslint-plugin-svelte")
	if got := describe(p); strings.Contains(got, "tsconfig.json is yours") || strings.Contains(got, "add -D eslint ") {
		t.Errorf("plan asks for what is there: %s", got)
	}
	apply(t, p)
	const branch = "frip/setup-tooling-extension"
	wants(t, git(t, dir, "show", branch+":extension/eslint.config.js"), "./eslint.shared.js", "./eslint.extension.js", "...last]")
	wants(t, git(t, dir, "show", branch+":extension/tests/setup/fake-browser.setup.ts"), "// shared")
	wants(t, git(t, dir, "show", branch+":.fripouille.yml"), "tooling/browser-extension: {version: 1, path: extension/eslint.extension.js}")
}

func TestPull_toolingOwnESLintFile(t *testing.T) {
	const own = "export default [];\n"
	o := newOnline(t)
	o.extensionUnits(t)
	opts := o.options(t, "tooling", o.repo(t, "anklipper", extensionRepo(map[string]string{"eslint.config.js": own, "tests/setup/fake-browser.setup.ts": "// ours\n"})))
	opts.Component = "extension"
	p := plan(t, opts)
	wants(t, describe(p), "replacing extension/tests/setup/fake-browser.setup.ts")
	if pull := open(t, p); pull.LeaveOpen == "" {
		t.Error("the pull request merges by itself")
	}
	if got := o.show(t, "anklipper", "extension/eslint.config.js"); got != own {
		t.Errorf("eslint.config.js = %q, want it unchanged", got)
	}
	wants(t, o.gh.pulls["me/anklipper"].Body, "extension/eslint.config.js is yours", `from "./eslint.shared.js"`, `from "./eslint.extension.js"`, "pnpm add -D")
}

func TestMake_toolingNewPythonProject(t *testing.T) {
	e := newEnv(t)
	e.toolingUnits(t)
	dir := e.repo(t, "events", pyRepo(nil))
	p := plan(t, e.options(t, "tooling", dir))
	wants(t, describe(p), "with a first .coveragerc.toml, .ruff.toml, pytest.toml and ty.toml")
	apply(t, p)
	git(t, dir, "merge", "-q", "--ff-only", "frip/setup-tooling")
	if yml := git(t, dir, "show", "HEAD:.fripouille.yml"); strings.Count(yml, "tooling/") != 1 {
		t.Errorf("recorded more than ruff: %s", yml)
	}

	git(t, dir, "rm", "-q", "ty.toml")
	git(t, dir, "-c", "user.name=t", "-c", "user.email=t@example.com", "commit", "-qm", "chore: use ty as it is")
	if p := plan(t, e.options(t, "tooling", dir)); len(p.Steps)+len(p.Leave) != 0 || strings.Contains(describe(p), "ruff") {
		t.Errorf("a file deleted later: %s", describe(p))
	}
}

func TestPull_toolingTestSettingsThere(t *testing.T) {
	o, p := planTooling(t, "music-tools", pyRepo(map[string]string{
		"pyproject.toml": "[tool.pytest.ini_options]\naddopts = \"-q\"\n", ".coveragerc": "[run]\n", ".ruff.toml": extend + "\n",
	}))
	if pull := open(t, p); pull.LeaveOpen == "" {
		t.Error("the pull request merges by itself")
	}
	files := strings.Fields(git(t, filepath.Join(o.remotes, "me", "music-tools.git"), "ls-tree", "--name-only", o.gh.pulls["me/music-tools"].Head))
	if !slices.Contains(files, "ty.toml") || slices.Contains(files, "pytest.toml") || slices.Contains(files, ".coveragerc.toml") {
		t.Errorf("the branch has %v", files)
	}
}
