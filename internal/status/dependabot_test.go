package status_test

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/gotofritz/fripouille/internal/hub"
	"github.com/gotofritz/fripouille/internal/status"
)

// @openspec strand-tooling#new-shared-workflow
// @openspec strand-tooling#everything-there-already
func TestRun_dependabot(t *testing.T) {
	root := t.TempDir()
	const (
		file     = ".github/dependabot.yml"
		workflow = ".github/workflows/pr-title.yml"
		synced   = "components: {}\nsynced:\n  .:\n    github/pr-title: {version: 1, path: " + workflow + "}\n"
		entry    = "- package-ecosystem: github-actions\n  directory: /\n  schedule:\n    interval: weekly\n  commit-message:\n    prefix: ci\n    include: scope\n  groups:\n    github-actions-minor-patch:\n      update-types: [minor, patch]\n"
		begin    = "version: 2\nupdates:\n# frip:begin tooling/dependabot\n"
		end      = "# frip:end tooling/dependabot\n"
	)
	repo := func(name, yml, dependabot string, others ...string) {
		files := map[string][]byte{workflow: []byte("on: push\n")}
		if dependabot != "" {
			files[file] = []byte(dependabot)
		}
		for _, f := range others {
			files[f] = []byte("on: push\n")
		}
		repoWith(t, filepath.Join(root, name), yml, files)
	}
	repo("origin", synced, begin+entry+end)
	repo("receiver", synced, begin+entry+end, ".github/workflows/ci.yml")
	repo("absent", synced, "", ".github/workflows/ci.yml")
	repo("only-shared", synced, "")
	repo("own", synced, "updates:\n"+entry, ".github/workflows/ci.yml")
	repo("without", "components: {}\nnot_needed:\n  .: [tooling/dependabot]\n", "")
	repo("broken", synced, begin)

	instances := map[string]hub.Instance{"origin": {Path: filepath.Join(root, "origin")}}
	units := map[string]hub.Unit{"github/pr-title": {Versions: map[int]hub.Version{1: {From: "origin", Fingerprint: "x"}}}}
	res := run(t, status.Options{Root: root, Units: units, Instances: instances, Strands: strandsNamed("tooling")})
	for name, want := range map[string]string{
		"origin": status.StateCurrent, "receiver": status.StateBehind, "absent": "missing", "only-shared": "", "own": "", "without": "", "broken": "",
	} {
		got := ""
		if is := res.Report.ByInstance[name].Strands["tooling"]; is != nil {
			if u, ok := is.Components["."].Units["dependabot"]; ok {
				got = u.Version.State
			} else if slices.Contains(is.MissingUnits["."], "dependabot") {
				got = "missing"
			}
			if broken := is.Broken[file]; (broken != "") != (name == "broken") {
				t.Errorf("%s: broken = %q", name, broken)
			}
		}
		if got != want {
			t.Errorf("%s: %q, want %q", name, got, want)
		}
	}
	if got := strings.Join(status.Summarize(res.Report).ByInstance["receiver"].Issues, "\n"); !strings.Contains(got, "unit dependabot is behind: frip update writes it again") {
		t.Errorf("issues = %s", got)
	}
}
