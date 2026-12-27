package setup_test

import (
	"maps"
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
	wants(t, describe(p), "with a first .claude/settings.json, AGENTS.md and CLAUDE.md", "it stays open")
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

func TestPull_agentsFileThere(t *testing.T) {
	o := newOnline(t)
	o.agentsUnits(t)
	own := map[string]string{"AGENTS.md": "# Ours\n@.agents/rules/common.md\n", "CLAUDE.md": "@AGENTS.md\n", ".claude/settings.json": "{}\n"}
	withPython := maps.Clone(own)
	withPython[".agents/rules/python.md"] = "python\n" // kept for other repositories
	open(t, plan(t, o.options(t, "agents", o.repo(t, "timbuktu", goRepo(withPython)))))
	for p, want := range own {
		if got := o.show(t, "timbuktu", p); got != want {
			t.Errorf("%s = %q, want it unchanged", p, got)
		}
	}
	body := o.gh.pulls["me/timbuktu"].Body
	wants(t, body, "AGENTS.md is yours", "@.agents/rules/go.md\n@.agents/rules/cli.md\n", ".claude/settings.json is yours", "check-tdd.sh", "left for you")
	for _, name := range []string{"common", "python"} {
		if strings.Contains(body, "@.agents/rules/"+name+".md") {
			t.Errorf("the description asks for the import of %s:\n%s", name, body)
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
	const branch = "frip/setup-agents"
	want := []string{
		".agents/rules/tdd.md", ".agents/skills/tdd/SKILL.md", ".claude/hooks/check-tdd.sh", ".claude/settings.json", ".claude/skills/mine/SKILL.md", ".claude/skills/tdd",
		".fripouille.yml", "AGENTS.md", "CLAUDE.md", "pyproject.toml", "x.py",
	}
	if got := files(t, dir, branch); !reflect.DeepEqual(got, want) {
		t.Errorf("branch has %v, want %v", got, want)
	}
	git(t, dir, "switch", "-q", branch)
	e.wantCurrent(t, "api", "agents", "tdd")
	if p := plan(t, opts); len(p.Steps)+len(p.Leave) != 0 {
		t.Errorf("again: %s", describe(p))
	}
}
