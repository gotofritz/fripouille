package status_test

import (
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/gotofritz/fripouille/internal/fingerprint"
	"github.com/gotofritz/fripouille/internal/hub"
	"github.com/gotofritz/fripouille/internal/status"
)

const (
	ignoreBegin = "# frip:begin tooling/gitignore\n"
	ignoreEnd   = "# frip:end tooling/gitignore\n"
	noYml       = "components: {}\n"
	ignoreYml   = "components: {}\nsynced:\n  .:\n    tooling/gitignore: {version: 1, path: .gitignore}\n"
)

func blockUnits() map[string]hub.Unit {
	fp := fingerprint.OfFiles(map[string][]byte{".gitignore": []byte(".env\n")})
	return map[string]hub.Unit{
		"tooling/gitignore":  {Versions: map[int]hub.Version{1: {Fingerprint: fp}}},
		"tooling/pre-commit": {Versions: map[int]hub.Version{1: {Fingerprint: "x"}}},
		"tooling/ruff":       {Versions: map[int]hub.Version{1: {Fingerprint: "x"}}},
	}
}

func TestRun_toolingBlocks(t *testing.T) {
	root := t.TempDir()
	repo := func(name, yml string, files map[string]string) {
		content := map[string][]byte{}
		for f, c := range files {
			content[f] = []byte(c)
		}
		repoWith(t, filepath.Join(root, name), yml, content)
	}
	repo("current", ignoreYml, map[string]string{".gitignore": ignoreBegin + ".env\n" + ignoreEnd + "output/\n"})
	repo("same", ignoreYml, map[string]string{".gitignore": "bin/\n" + ignoreBegin + "  .env\r\n" + ignoreEnd})
	repo("modified", ignoreYml, map[string]string{".gitignore": ignoreBegin + ".envrc\n" + ignoreEnd})
	repo("without", "components: {}\nnot_needed:\n  .: [tooling/pre-commit]\n", map[string]string{".gitignore": ".env\n", "infra/.gitignore": ignoreBegin + ignoreEnd})
	repo("empty", noYml, map[string]string{"README.md": "x\n"})
	repo("broken", ignoreYml, map[string]string{".gitignore": "a\n" + ignoreBegin + ".env\n"})
	repo("nested", noYml, map[string]string{"server/pyproject.toml": "[project]\nname = \"x\"\n", "server/.gitignore": ignoreBegin + ".env\n" + ignoreEnd})

	res := run(t, status.Options{Root: root, Units: blockUnits(), Strands: strandsNamed("tooling")})
	tooling := func(name string) *status.InstanceStrand {
		is := res.Report.ByInstance[name].Strands["tooling"]
		if is == nil {
			t.Fatalf("%s has no tooling strand", name)
		}
		return is
	}
	for name, want := range map[string]string{"current": status.StateCurrent, "same": status.StateCurrent, "modified": status.StateModified} {
		if got := tooling(name).Components["."].Units["gitignore"].Version.State; got != want {
			t.Errorf("%s: state = %q, want %q", name, got, want)
		}
	}
	for name, want := range map[string]map[string][]string{
		"current": {".": {"pre-commit"}},
		"without": {".": {"gitignore"}},
		"empty":   {".": {"gitignore", "pre-commit"}},
		"broken":  {".": {"pre-commit"}},
		"nested":  {".": {"gitignore", "pre-commit"}, "server": {"ruff"}},
	} {
		if got := tooling(name).MissingUnits; !reflect.DeepEqual(got, want) {
			t.Errorf("%s: missing = %v, want %v", name, got, want)
		}
	}
	if got := keys(tooling("without").Components["."].Files); !slices.Equal(got, []string{".gitignore"}) {
		t.Errorf("files = %v, want the top .gitignore only", got)
	}
	issues := strings.Join(status.Summarize(res.Report).ByInstance["broken"].Issues, "\n")
	if want := "tooling .: .gitignore: # frip:begin tooling/gitignore at line 2 has no # frip:end tooling/gitignore"; !strings.Contains(issues, want) {
		t.Errorf("issues = %s, want %s", issues, want)
	}
}
