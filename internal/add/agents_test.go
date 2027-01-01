package add_test

import (
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/gotofritz/fripouille/internal/gitx"
)

const linkToTDD = "../../.agents/skills/tdd"

// agentsUnits puts some units of the agents strand in the store.
func (e *env) agentsUnits(t *testing.T) {
	t.Helper()
	for _, name := range []string{"common", "openspec", "python", "go", "cli"} {
		e.version(t, "agents/"+name, 1, map[string]string{".agents/rules/" + name + ".md": name + "\n"})
	}
	e.version(t, "agents/tdd", 1, map[string]string{
		".agents/rules/tdd.md": "tdd\n", ".agents/skills/tdd/SKILL.md": "skill\n",
		".claude/skills/tdd": string(gitx.Link(linkToTDD)), ".claude/hooks/check-tdd.sh": "exit 0\n",
	})
}

func pyRepo(extra map[string]string) map[string]string {
	files := map[string]string{".fripouille.yml": "components: {}\n", "pyproject.toml": "[project]\nname = \"x\"\n", "x.py": "x = 1\n"}
	for p, c := range extra {
		files[p] = c
	}
	return files
}

func TestPull_firstAgentsFile(t *testing.T) {
	needLinks(t)
	o := newOnline(t)
	o.agentsUnits(t)
	p := plan(t, o.options(t, "agents", o.repo(t, "yarkie", pyRepo(nil))))
	wants(t, describe(p), "with a first .claude/settings.json, AGENTS.md and CLAUDE.md", ".claude/settings.json")
	if pull := open(t, p); pull.LeaveOpen == "" {
		t.Error("the pull request merges by itself")
	}
	wants(t, o.show(t, "yarkie", "AGENTS.md"), "@.agents/rules/common.md\n@.agents/rules/tdd.md\n@.agents/rules/openspec.md\n@.agents/rules/python.md\n")
	wants(t, o.show(t, "yarkie", "CLAUDE.md"), "@AGENTS.md")
	wants(t, o.show(t, "yarkie", ".claude/settings.json"), ".claude/hooks/check-tdd.sh")
	if got := o.show(t, "yarkie", ".claude/skills/tdd"); got != linkToTDD {
		t.Errorf("link = %q", got)
	}
}

// @openspec strand-agents#agents-md-there
// @openspec strand-agents#settings-there
func TestPull_agentsFileThere(t *testing.T) {
	o := newOnline(t)
	o.agentsUnits(t)
	own := map[string]string{"AGENTS.md": "# Ours\n", "CLAUDE.md": "@AGENTS.md\n", ".claude/settings.json": "{}\n"}
	withPython := maps.Clone(own)
	withPython[".agents/rules/python.md"] = "python\n" // kept for other repositories
	pull := open(t, plan(t, o.options(t, "agents", o.repo(t, "timbuktu", goRepo(withPython)))))
	if pull.LeaveOpen == "" {
		t.Error("the pull request merges by itself")
	}
	for p, want := range own {
		if got := o.show(t, "timbuktu", p); got != want {
			t.Errorf("%s = %q, want it unchanged", p, got)
		}
	}
	body := o.gh.pulls["me/timbuktu"].Body
	wants(t, body, "AGENTS.md is yours", "@.agents/rules/go.md\n@.agents/rules/cli.md\n", ".claude/settings.json is yours", "check-tdd.sh", "left for you")
	if strings.Contains(body, "@.agents/rules/python.md") {
		t.Errorf("the description asks for the import of python:\n%s", body)
	}
}

// @openspec strand-agents#import-added
// @openspec strand-agents#import-there-already
// @openspec update#import-in-agents-md
func TestPull_imports(t *testing.T) {
	const before, after = "# Ours\n@.agents/rules/common.md\n@.agents/rules/tdd.md\n", "\nOur text.\n"
	for name, tt := range map[string]struct {
		settings string
		unit     string
		want     string
		open     bool
	}{
		"added":               {".claude/hooks/check-tdd.sh", "", before + "@.agents/rules/openspec.md\n@.agents/rules/go.md\n@.agents/rules/cli.md\n" + after, false},
		"there already":       {".claude/hooks/check-tdd.sh", "common", before + after, false},
		"a hook is left over": {"{}", "", before + "@.agents/rules/openspec.md\n@.agents/rules/go.md\n@.agents/rules/cli.md\n" + after, true},
	} {
		t.Run(name, func(t *testing.T) {
			needLinks(t)
			o := newOnline(t)
			o.agentsUnits(t)
			opts := o.options(t, "agents", o.repo(t, "timbuktu", goRepo(map[string]string{
				"AGENTS.md": before + after, "CLAUDE.md": "@AGENTS.md\n", ".claude/settings.json": tt.settings + " .claude/hooks/check-branch-name.sh .claude/hooks/check-shared-files.sh",
			})))
			opts.Unit = tt.unit
			p := plan(t, opts)
			pull := open(t, p)
			if got := o.show(t, "timbuktu", "AGENTS.md"); got != tt.want {
				t.Errorf("AGENTS.md = %q, want %q", got, tt.want)
			}
			if (pull.LeaveOpen != "") != tt.open {
				t.Errorf("left open because %q, want %v", pull.LeaveOpen, tt.open)
			}
			body := o.gh.pulls["me/timbuktu"].Body
			if strings.Contains(describe(p), "replacing") || strings.Contains(body, "AGENTS.md is yours") {
				t.Errorf("plan = %s\nbody = %s", describe(p), body)
			}
			if tt.unit != "" {
				if strings.Contains(body, "AGENTS.md") {
					t.Errorf("the description names AGENTS.md:\n%s", body)
				}
				return
			}
			wants(t, body, "- adds @.agents/rules/openspec.md, @.agents/rules/go.md and @.agents/rules/cli.md to AGENTS.md, and changes no other line\n",
				"AGENTS.md may now repeat what the shared files say")
		})
	}
}

// @openspec strand-agents#agents-md-is-a-link
func TestMake_agentsFileIsLink(t *testing.T) {
	needLinks(t)
	e := newEnv(t)
	e.agentsUnits(t)
	const claude = "@.agents/rules/common.md\n"
	put(t, filepath.Join(e.root, "api"), "CLAUDE.md", claude)
	if err := os.Symlink("CLAUDE.md", filepath.Join(e.root, "api", "AGENTS.md")); err != nil {
		t.Fatal(err)
	}
	dir := e.repo(t, "api", pyRepo(nil))
	p := plan(t, e.options(t, "agents", dir))
	wants(t, describe(p), "AGENTS.md is yours", "@.agents/rules/python.md")
	apply(t, p)
	for f, want := range map[string]string{"AGENTS.md": "CLAUDE.md", "CLAUDE.md": claude} {
		if got := git(t, dir, "show", branch+":"+f); got != want {
			t.Errorf("%s = %q, want %q", f, got, want)
		}
	}
}

// A skill in the folder where the link goes gives way to it.
func TestMake_agentsOldSkill(t *testing.T) {
	needLinks(t)
	e := newEnv(t)
	e.agentsUnits(t)
	dir := e.repo(t, "api", pyRepo(map[string]string{".claude/skills/tdd/SKILL.md": "old\n", ".claude/skills/mine/SKILL.md": "mine\n"}))
	opts := e.options(t, "agents", dir)
	opts.Unit = "tdd"
	p := plan(t, opts)
	wants(t, describe(p), "add agents/tdd version 1", "removing .claude/skills/tdd/SKILL.md")
	if strings.Contains(describe(p), "replacing") {
		t.Errorf("plan = %s", describe(p))
	}
	apply(t, p)
	want := []string{
		".agents/rules/tdd.md", ".agents/skills/tdd/SKILL.md", ".claude/hooks/check-tdd.sh", ".claude/settings.json", ".claude/skills/mine/SKILL.md", ".claude/skills/tdd",
		".fripouille.yml", "AGENTS.md", "CLAUDE.md", "pyproject.toml", "x.py",
	}
	if got := files(t, dir, branch); !reflect.DeepEqual(got, want) {
		t.Errorf("branch has %v, want %v", got, want)
	}
	git(t, dir, "switch", "-q", branch)
	e.wantCurrent(t, "api", "agents", "tdd")
	if p := plan(t, opts); describe(p) != "" {
		t.Errorf("again: %s", describe(p))
	}
}

// sevenUnits are those of the agents strand that a command in Go lacks.
func (e *env) sevenUnits(t *testing.T) []string {
	t.Helper()
	e.agentsUnits(t)
	for _, name := range []string{"deai", "ponytail"} {
		e.version(t, "agents/"+name, 1, map[string]string{".agents/skills/" + name + "/SKILL.md": name + "\n"})
	}
	return []string{"agents/common", "agents/openspec", "agents/tdd", "agents/go", "agents/cli", "agents/deai", "agents/ponytail"}
}

func TestPull_tooManyToName(t *testing.T) {
	o := newOnline(t)
	units := o.sevenUnits(t)
	p := plan(t, o.options(t, "agents", o.repo(t, "timbuktu", goRepo(nil))))
	open(t, p)
	pr := o.gh.pulls["me/timbuktu"]
	if pr.Title != "chore: frip update: add 7 units" {
		t.Errorf("title = %q", pr.Title)
	}
	for _, u := range units {
		wants(t, pr.Body, "- adds "+u+" version 1")
	}
}

func TestDoWithout_tooManyToName(t *testing.T) {
	o := newOnline(t)
	units := o.sevenUnits(t)
	o.repo(t, "timbuktu", goRepo(nil))
	w := all(t, o.options(t, "agents", o.root))["me/timbuktu"].without(t)
	open(t, w)
	pr := o.gh.pulls["me/timbuktu"]
	if pr.Title != "chore: frip update: do without 7 units" {
		t.Errorf("title = %q", pr.Title)
	}
	wants(t, pr.Body, units...)
}
