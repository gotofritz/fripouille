package update_test

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/gotofritz/fripouille/internal/instance"
	"github.com/gotofritz/fripouille/internal/update"
)

const (
	dependabotFile = ".github/dependabot.yml"
	goUpdates      = "  # frip:begin tooling/dependabot\n  - package-ecosystem: gomod\n    directory: /\n    schedule:\n      interval: weekly\n    commit-message:\n      prefix: chore\n      include: scope\n    groups:\n      gomod-minor-patch:\n        update-types: [minor, patch]\n  # frip:end tooling/dependabot\n"
	dependabotHead = "# mine\nversion: 2\nupdates:\n"
	ownUpdates     = "  - package-ecosystem: docker\n    directory: /\n"
)

func updateDependabot(t *testing.T, e *env, dir string) update.InstancePlan {
	t.Helper()
	o := e.opts(dir)
	o.Config.MaxDepth = 2
	p, err := update.Make(t.Context(), o)
	if err != nil {
		t.Fatal(err)
	}
	return only(t, p)
}

// @openspec update#up-to-date
// @openspec update#edited-block
func TestUpdate_dependabot(t *testing.T) {
	e := newEnv(t)
	current := dependabotHead + goUpdates + ownUpdates
	dir := e.instance(t, "current", map[string]string{dependabotFile: current}, "")
	if ip := updateDependabot(t, e, dir); len(ip.Units)+len(ip.Files)+len(ip.Warnings) != 0 {
		t.Errorf("up to date: %+v", ip)
	}
	dir = e.instance(t, "edited", map[string]string{dependabotFile: strings.Replace(current, "weekly", "daily", 1)}, "")
	ip := updateDependabot(t, e, dir)
	if got := string(ip.Files[dependabotFile]); got != current || len(ip.Files) != 1 {
		t.Errorf("edited: %s", got)
	}
	if len(ip.Units) != 1 || ip.Units[0].Key != "tooling/dependabot" || !ip.Units[0].Computed {
		t.Errorf("units = %+v", ip.Units)
	}
	if res, err := update.Apply(t.Context(), e.opts(dir), ip); err != nil {
		t.Fatal(err)
	} else if got := git(t, dir, "log", "-1", "--format=%s", res.Branch); strings.TrimSpace(got) != "chore: frip update tooling/dependabot" {
		t.Errorf("subject = %q", got)
	}
	for name, content := range map[string]string{"without": dependabotHead + ownUpdates, "none": ""} {
		dir = e.instance(t, name, map[string]string{dependabotFile: content}, "")
		ip := updateDependabot(t, e, dir)
		if wantAdded(t, ip, "tooling/dependabot"); ip.LeaveOpen() == "" || ip.Files[instance.FileName] != nil {
			t.Errorf("%s: plan = %+v", name, ip)
		}
	}
	dir = e.instance(t, "broken", map[string]string{dependabotFile: "updates:\n# frip:begin tooling/dependabot\n"}, "")
	if ip := updateDependabot(t, e, dir); len(ip.Files) != 0 || len(ip.Added.Notes) != 1 || !strings.Contains(ip.Added.Notes[0], "has no # frip:end") {
		t.Errorf("broken: %+v", ip)
	}
}

// @openspec update#new-component
func TestPulls_dependabotNewComponent(t *testing.T) {
	e, g := newEnv(t), newGitHub(t)
	dir := e.instance(t, "a", map[string]string{dependabotFile: dependabotHead + goUpdates + ownUpdates, "ui/package.json": "{}\n", "ui/src/a.ts": "x\n"}, "")
	g.publish(t, dir, "a")
	write(t, filepath.Join(dir, "local/package.json"), "{}\n")
	o := e.prOpts(g)
	o.Config.MaxDepth = 2
	p, opened, failed := open(t, o)
	if len(opened) != 1 || len(failed) != 0 {
		t.Fatalf("opened %v, failed %v", opened, failed)
	}
	got := string(only(t, p).Files[dependabotFile])
	if !strings.HasPrefix(got, dependabotHead) || !strings.HasSuffix(got, ownUpdates) || !strings.Contains(got, "npm\n    directory: /ui\n") || strings.Contains(got, "/local") {
		t.Errorf("file = %s", got)
	}
	if body := g.pulls["me/a"].Body; !strings.Contains(body, "- `tooling/dependabot`, worked out again\n") {
		t.Errorf("body = %s", body)
	}
}

// The block goes by what the other units become in the same update.
func TestUpdate_dependabotAfterOtherUnits(t *testing.T) {
	e := newEnv(t)
	const hooks, v1 = ".pre-commit-config.yaml", "- repo: https://example.com/a\n"
	e.versionOf(t, "tooling/pre-commit", hooks, 1, map[string]string{hooks: v1})
	e.versionOf(t, "tooling/pre-commit", hooks, 2, map[string]string{hooks: v1 + "- repo: https://example.com/b\n"})
	dir := e.instance(t, "a", map[string]string{
		dependabotFile:    dependabotHead + goUpdates,
		hooks:             "repos:\n# frip:begin tooling/pre-commit\n" + v1 + "# frip:end tooling/pre-commit\n- repo: https://example.com/own\n",
		instance.FileName: "components: {}\nsynced:\n  .:\n    tooling/pre-commit: {version: 1, path: .pre-commit-config.yaml}\n",
	}, "")
	if got := string(updateDependabot(t, e, dir).Files[dependabotFile]); !strings.Contains(got, "- dependency-name: https://example.com/b\n") {
		t.Errorf("file = %s", got)
	}
}
