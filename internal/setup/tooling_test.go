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
	wants(t, describe(p), "add tooling/ruff version 1 to tools on the new branch frip/setup-tooling-tools", "with a first tools/.ruff.toml")
	apply(t, p)
	const branch = "frip/setup-tooling-tools"
	want := append(slices.Clone(head), "tools/.ruff.toml", "tools/ruff.shared.toml")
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
	if strings.Contains(body, "is yours") {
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
	opts := e.options(t, "tooling", e.repo(t, "events", twoComponents()))
	opts.Component = "ui"
	if p := plan(t, opts); len(p.Steps)+len(p.Leave)+len(p.Notes) != 0 {
		t.Errorf("plan = %s", describe(p))
	}
}
