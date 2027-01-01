package update_test

import (
	"context"
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/gotofritz/fripouille/internal/add"
	"github.com/gotofritz/fripouille/internal/instance"
	"github.com/gotofritz/fripouille/internal/strand"
	"github.com/gotofritz/fripouille/internal/update"
)

const (
	retryFile = ".github/workflows/retry.yml"
	titleFile = ".github/workflows/pr-title.yml"
	macJob    = "on: push\njobs:\n  t: { runs-on: macos-15 }\n"
)

// limited are e's options for one strand, unit or component.
func (e *env) limited(t *testing.T, cwd, strandName, unit, component string) update.Options {
	t.Helper()
	o := e.opts(cwd)
	o.Config.MaxDepth = 2
	o.Unit, o.Component = unit, component
	for _, s := range strand.All() {
		if s.Name() == strandName {
			o.Strand = s
		}
	}
	return o
}

func made(t *testing.T, o update.Options) update.InstancePlan {
	t.Helper()
	p, err := update.Make(t.Context(), o)
	if err != nil {
		t.Fatal(err)
	}
	return only(t, p)
}

func keys(items []add.Item) []string {
	out := []string{}
	for _, i := range items {
		out = append(out, i.String())
	}
	return out
}

func wantAdded(t *testing.T, ip update.InstancePlan, want ...string) {
	t.Helper()
	if got := keys(ip.Added.Units); !slices.Equal(got, want) {
		t.Errorf("%s: added = %q, want %q (notes %q, warnings %q)", ip.Name, got, want, ip.Added.Notes, ip.Warnings)
	}
}

// @openspec update#both-in-one-commit
// @openspec update#some-of-each
// @openspec update#only-shared-files
func TestPulls_updateAndAdd(t *testing.T) {
	e, g := goEnv(t), newGitHub(t)
	e.versionOf(t, "github/pr-title", titleFile, 1, map[string]string{titleFile: "title\n"})
	g.publish(t, behind(t, e, "a"), "a")
	p, opened, failed := open(t, e.prOpts(g))
	if len(failed) != 0 || len(opened) != 1 {
		t.Fatal(opened, failed)
	}
	ip := only(t, p)
	wantAdded(t, ip, "github/pr-title version 1")
	pr := g.pulls["me/a"]
	if pr.Title != "chore: frip update: add github/pr-title v1, update make/go to v4" {
		t.Errorf("title = %q", pr.Title)
	}
	for _, want := range []string{"`make/go` 3 to 4", "adds github/pr-title version 1"} {
		if !strings.Contains(pr.Body, want) {
			t.Errorf("description lacks %q:\n%s", want, pr.Body)
		}
	}
	bare := g.root + "/me/a.git"
	if n := strings.TrimSpace(git(t, bare, "rev-list", "--count", "main.."+pr.Head)); n != "1" {
		t.Errorf("%s commits, want 1", n)
	}
	if got := git(t, bare, "diff", "--name-only", "main", pr.Head); got != ".fripouille.yml\n"+titleFile+"\nmk/go.mk\n" {
		t.Errorf("changed %q", got)
	}
	if opened[0].LeaveOpen != "" {
		t.Errorf("left open: %s", opened[0].LeaveOpen)
	}
}

// @openspec update#job-on-macos
func TestUpdate_updateCallsForAnotherUnit(t *testing.T) {
	e := newEnv(t)
	e.versionOf(t, "github/pr-title", titleFile, 1, map[string]string{titleFile: "one\n"})
	e.versionOf(t, "github/pr-title", titleFile, 2, map[string]string{titleFile: macJob})
	e.versionOf(t, "github/retry", retryFile, 1, map[string]string{retryFile: "retry\n"})
	dir := e.instance(t, "a", map[string]string{titleFile: "one\n",
		instance.FileName: "components: {}\nsynced:\n  .:\n    github/pr-title: { version: 1, path: " + titleFile + " }\n"}, "")
	wantAdded(t, only(t, plan(t, e, dir)), "github/retry version 1")
}

// @openspec update#not-provisioned-yet
// @openspec update#asked-for-by-name
func TestUpdate_settingsNotRecorded(t *testing.T) {
	e := settingsEnv(t)
	e.versionOf(t, "github/pr-title", titleFile, 1, map[string]string{titleFile: "title\n"})
	dir := e.instance(t, "new-tool", nil, "")
	ip := only(t, plan(t, e, dir))
	wantAdded(t, ip, "github/pr-title version 1")
	if !ip.Unprovisioned || ip.Files["infra/main.tf"] != nil {
		t.Errorf("plan = %+v", ip)
	}
	if _, err := update.Make(t.Context(), e.limited(t, dir, "github", "settings", "")); err == nil || !strings.Contains(err.Error(), "frip provision") {
		t.Errorf("by name: error = %v", err)
	}
	if ip := made(t, e.limited(t, dir, "make", "", "")); ip.Unprovisioned {
		t.Error("frip update make speaks of the settings")
	}
	without := e.instance(t, "without", map[string]string{instance.FileName: "components: {}\nnot_needed:\n  .: [github/settings]\n"}, "")
	if only(t, plan(t, e, without)).Unprovisioned {
		t.Error("declared as not needed, and still named")
	}
	// Recorded, they are like any other unit.
	there := e.instance(t, "there", map[string]string{moduleMain: "a\n", "infra/versions.tf": "v\n", workflow: "one\n", instance.FileName: settingsYML}, "")
	if ip := made(t, e.limited(t, there, "github", "settings", "")); ip.Unprovisioned || string(ip.Files[moduleMain]) != "b\n" {
		t.Errorf("recorded: %+v", ip)
	}
}

// @openspec update#one-strand
// @openspec update#one-component
func TestUpdate_part(t *testing.T) {
	e := goEnv(t)
	const tdd = ".agents/rules/tdd.md"
	e.versionOf(t, "agents/tdd", tdd, 1, map[string]string{tdd: "# TDD\n"})
	dir := behind(t, e, "a")
	ip := made(t, e.limited(t, dir, "agents", "", ""))
	wantAdded(t, ip, "agents/tdd version 1")
	if len(ip.Units) != 0 || ip.Files["mk/go.mk"] != nil {
		t.Errorf("agents only, but: %+v", ip.Units)
	}
	ip = made(t, e.limited(t, dir, "make", "go", ""))
	if wantAdded(t, ip); len(ip.Units) != 1 {
		t.Errorf("units = %+v", ip.Units)
	}

	e.versionOf(t, "tooling/ruff", "ruff.shared.toml", 1, map[string]string{"ruff.shared.toml": "line-length = 100\n"})
	e.versionOf(t, "tooling/eslint", "eslint.shared.js", 1, map[string]string{"eslint.shared.js": "1\n"})
	e.versionOf(t, "tooling/gitignore", ".gitignore", 1, map[string]string{".gitignore": ".env\n"})
	both := e.instance(t, "nutrisho", map[string]string{
		"server/pyproject.toml": "[project]\nname = \"x\"\n", "server/x.py": "x = 1\n",
		"extension/package.json": "{}\n", "extension/tsconfig.json": "{}\n", "extension/a.ts": "let a = 1\n",
		instance.FileName: "components:\n  server: {}\n  extension: {}\n",
	}, "")
	wantAdded(t, made(t, e.limited(t, both, "tooling", "", "server")), "tooling/ruff version 1 in server")
	// A block is the repository's, whatever folder the user is in.
	wantAdded(t, made(t, e.limited(t, both+"/server", "tooling", "gitignore", "")), "tooling/gitignore version 1")
}

// @openspec update#unknown-unit
// @openspec update#declared-as-not-needed
// @openspec update#another-language
func TestUpdate_refusals(t *testing.T) {
	e := goEnv(t)
	e.versionOf(t, "github/retry", retryFile, 1, map[string]string{retryFile: "retry\n"})
	dir := e.instance(t, "a", map[string]string{instance.FileName: "components: {}\nnot_needed:\n  .: [github/retry]\n"}, "")
	for _, tt := range []struct{ unit, component, want string }{
		{"ci", "", "ci-go"},
		{"retry", "", "not_needed"},
		{"pr-title", "", "the store has no github/pr-title"},
		{"", "nope", "nope is not a component"},
	} {
		if _, err := update.Make(t.Context(), e.limited(t, dir, "github", tt.unit, tt.component)); err == nil || !strings.Contains(err.Error(), tt.want) {
			t.Errorf("%+v: error = %v", tt, err)
		}
	}
	if _, err := update.Make(t.Context(), e.limited(t, e.root, "make", "", "ui")); err == nil || !strings.Contains(err.Error(), "--component") {
		t.Errorf("component in the root: error = %v", err)
	}
	// In the root, the one that does without is no reason to refuse.
	if ip := made(t, e.limited(t, e.root, "github", "retry", "")); len(ip.Files) != 0 {
		t.Errorf("files = %q", ip.Files)
	}
	e.versionOf(t, "github/audit-python", ".github/workflows/audit-python.yml", 1, map[string]string{".github/workflows/audit-python.yml": "x\n"})
	if ip := made(t, e.limited(t, dir, "github", "audit-python", "")); len(ip.Files)+len(ip.Added.Notes) != 0 {
		t.Errorf("another language: %+v", ip)
	}
}

// @openspec update#update-and-not-needed
// @openspec update#next-time
func TestWithout(t *testing.T) {
	e := goEnv(t)
	e.versionOf(t, "github/pr-title", titleFile, 1, map[string]string{titleFile: "title\n"})
	dir := behind(t, e, "a")
	o := e.opts(dir)
	ip := made(t, o)
	ip, err := update.Without(t.Context(), o, ip, ip.Added.Units)
	if err != nil {
		t.Fatal(err)
	}
	wantAdded(t, ip)
	if !reflect.DeepEqual(keys(ip.Without), []string{"github/pr-title version 1"}) || len(ip.Units) != 1 || ip.Files[titleFile] != nil {
		t.Errorf("plan = %+v", ip)
	}
	f, _ := instance.Parse(ip.Files[instance.FileName])
	if !slices.Contains(f.NotNeeded["."], "github/pr-title") || f.Synced["."]["make/go"].Version != 4 {
		t.Errorf("instance file = %s", ip.Files[instance.FileName])
	}
	res, err := update.Apply(t.Context(), o, ip)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.TrimSpace(git(t, dir, "log", "-1", "--format=%s", res.Branch)); got != "chore: frip update make/go to v4" {
		t.Errorf("subject = %q", got)
	}
	git(t, dir, "merge", "-q", "--ff-only", res.Branch)
	if ip := made(t, o); len(ip.Files) != 0 {
		t.Errorf("after the merge: %q", ip.Files)
	}
}

// @openspec update#two-components
func TestWithout_onlyThat(t *testing.T) {
	e := newEnv(t)
	e.versionOf(t, "tooling/ruff", "ruff.shared.toml", 1, map[string]string{"ruff.shared.toml": "line-length = 100\n"})
	e.versionOf(t, "tooling/eslint", "eslint.shared.js", 1, map[string]string{"eslint.shared.js": "1\n"})
	dir := e.instance(t, "nutrisho", map[string]string{
		"server/pyproject.toml": "[project]\nname = \"x\"\n", "server/x.py": "x = 1\n",
		"extension/package.json": "{}\n", "extension/tsconfig.json": "{}\n", "extension/a.ts": "let a = 1\n",
		instance.FileName: "components:\n  server: {} # Django\n  extension: {}\n",
	}, "")
	o := e.limited(t, dir, "tooling", "", "")
	ip := made(t, o)
	ip, err := update.Without(t.Context(), o, ip, ip.Added.Units)
	if err != nil {
		t.Fatal(err)
	}
	if len(ip.Files) != 1 {
		t.Errorf("files = %q", ip.Files)
	}
	f, _ := instance.Parse(ip.Files[instance.FileName])
	if !slices.Contains(f.NotNeeded["server"], "tooling/ruff") || !slices.Contains(f.NotNeeded["extension"], "tooling/eslint") || !strings.Contains(string(ip.Files[instance.FileName]), "# Django") {
		t.Errorf("instance file = %s", ip.Files[instance.FileName])
	}
	res, err := update.Apply(context.Background(), o, ip)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.TrimSpace(git(t, dir, "log", "-1", "--format=%s", res.Branch)); got != "chore: frip update: do without 2 units" {
		t.Errorf("subject = %q", got)
	}
}

// @openspec update#another-strand-nothing-to-do
func TestUpdate_computedBlockOnlyWithOthers(t *testing.T) {
	e := goEnv(t)
	stale := dependabotHead + strings.Replace(goUpdates, "weekly", "daily", 1)
	dir := e.instance(t, "a", map[string]string{"Makefile": "include mk/*.mk\n", dependabotFile: stale}, "")
	ip := made(t, e.limited(t, dir, "make", "", ""))
	wantAdded(t, ip, "make/go version 4")
	if string(ip.Files[dependabotFile]) != dependabotHead+goUpdates {
		t.Errorf("the block is not worked out again: %s", ip.Files[dependabotFile])
	}
	res, err := update.Apply(t.Context(), e.opts(dir), ip)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.TrimSpace(git(t, dir, "log", "-1", "--format=%s", res.Branch)); got != "chore: frip update: add make/go v4, update tooling/dependabot" {
		t.Errorf("subject = %q", got)
	}
	current := e.instance(t, "b", map[string]string{"mk/go.mk": v4MK, dependabotFile: stale}, "{ version: 4, path: mk/go.mk }")
	if ip := made(t, e.limited(t, current, "make", "", "")); len(ip.Files)+len(ip.Units) != 0 {
		t.Errorf("nothing to do for make, but: %q", ip.Files)
	}
}

// @openspec update#not-registered-on-github
func TestPulls_notRegistered(t *testing.T) {
	e, g := goEnv(t), newGitHub(t)
	dir := behind(t, e, "a")
	git(t, dir, "rm", "-q", "--cached", instance.FileName)
	git(t, dir, "commit", "-q", "-m", "x")
	g.publish(t, dir, "a")
	p, opened, _ := open(t, e.prOpts(g))
	if ip := only(t, p); len(opened) != 0 || ip.Err != nil || len(ip.Warnings) != 1 || !strings.Contains(ip.Warnings[0], "commit and push it first") {
		t.Errorf("plan = %+v", ip)
	}
}

// @openspec update#adopt-still-open
func TestPulls_otherInstancesGoOn(t *testing.T) {
	e, g := goEnv(t), newGitHub(t)
	g.publish(t, behind(t, e, "a"), "a")
	g.publish(t, behind(t, e, "b"), "b")
	g.open["me/a"] = []string{pullURL("me/a")}
	_, opened, failed := open(t, e.prOpts(g))
	if len(opened) != 1 || opened[0].Name != "b" || errors.Join(failed["a"], failed["b"]) != nil {
		t.Errorf("opened %+v, failed %v", opened, failed)
	}
}

// What the files of a seeded unit are is the user's business, also when they
// are gone, and one that is gone from a managed unit comes back.
func TestUpdate_gone(t *testing.T) {
	e := goEnv(t)
	for mode, want := range map[string][]string{"managed": {"make/go version 4"}, "seeded": {}} {
		dir := e.instance(t, mode, map[string]string{"README": "x"}, "{ version: 3, path: mk/go.mk, mode: "+mode+" }")
		ip := only(t, plan(t, e, dir))
		if wantAdded(t, ip, want...); len(ip.Warnings) != 0 {
			t.Errorf("%s: warnings %q", mode, ip.Warnings)
		}
	}
}

// @openspec update#one-unit-added
// @openspec update#one-unit-updated
// @openspec update#too-many-updates-to-name
func TestUpdate_subject(t *testing.T) {
	five := []string{"common", "go", "openspec", "tdd", "ponytail"}
	for name, tt := range map[string]struct {
		behind bool
		agents int
		docs   bool
		want   string
	}{
		"updated":        {behind: true, want: "chore: frip update make/go to v4"},
		"added":          {agents: 1, want: "chore: frip update: add agents/common v1"},
		"many":           {agents: 5, want: "chore: frip update: add 5 units"},
		"some of each":   {behind: true, agents: 5, want: "chore: frip update: add 5 units, update 1"},
		"first document": {docs: true, want: "chore: frip update: add a first docs/user-guide.md"},
	} {
		t.Run(name, func(t *testing.T) {
			e := goEnv(t)
			files := map[string]string{"mk/go.mk": v4MK, "AGENTS.md": "@.agents/rules/common.md\n"}
			synced := "{ version: 4, path: mk/go.mk }"
			if tt.behind {
				files["mk/go.mk"], synced = v3MK, "{ version: 3, path: mk/go.mk }"
			}
			for _, a := range five[:tt.agents] {
				main := ".agents/rules/" + a + ".md"
				if a == "ponytail" {
					main = ".agents/skills/ponytail/SKILL.md"
				}
				e.versionOf(t, "agents/"+a, main, 1, map[string]string{main: a + "\n"})
			}
			dir := e.instance(t, "a", files, synced)
			if tt.docs {
				git(t, dir, "rm", "-q", "docs/user-guide.md")
				git(t, dir, "commit", "-q", "-m", "gone")
			}
			res, err := update.Apply(t.Context(), e.opts(dir), only(t, plan(t, e, dir)))
			if err != nil {
				t.Fatal(err)
			}
			if got := strings.TrimSpace(git(t, dir, "log", "-1", "--format=%s", res.Branch)); got != tt.want {
				t.Errorf("subject = %q, want %q", got, tt.want)
			}
		})
	}
}
