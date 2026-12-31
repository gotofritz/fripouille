package status_test

import (
	"path/filepath"
	"reflect"
	"testing"

	"github.com/gotofritz/fripouille/internal/hub"
	"github.com/gotofritz/fripouille/internal/status"
)

func TestRun_docs(t *testing.T) {
	root := t.TempDir()
	const python = "[project]\nname = \"x\"\n"
	repoWith(t, filepath.Join(root, "yarkie"), "components: {}\n", map[string][]byte{
		"tools/pyproject.toml": []byte(python), "LICENSE": []byte("MIT, 2023\n"),
		"README.md":          []byte("![qa](https://img.shields.io/x.png) [License](LICENSE)\n"),
		"docs/user-guide.md": []byte("<!-- frip: still to be written. Delete this line once it is. -->\n"),
	})
	repoWith(t, filepath.Join(root, "events-calendar"), "components: {}\n", map[string][]byte{"openspec/x.md": []byte("x\n")})
	repoWith(t, filepath.Join(root, "template"), "components: {}\nnot_needed:\n  .: [docs/screenshot, docs/user-guide, docs/readme]\n", map[string][]byte{
		"pyproject.toml": []byte(python), "CONTRIBUTING.md": []byte("x\n"), "LICENSE.md": []byte("0BSD\n"), "docs/developer-guide.md": []byte("x\n"),
		"README.md": []byte("[a](CONTRIBUTING.md) [b](LICENSE.md) [c](docs/developer-guide.md) [d](../../releases)\n"),
	})
	units := map[string]hub.Unit{}
	for _, name := range []string{"contributing", "license"} {
		units["docs/"+name] = hub.Unit{Versions: map[int]hub.Version{1: {Fingerprint: "x"}}}
	}
	res := run(t, status.Options{Root: root, Units: units, Strands: strandsNamed("docs")})
	if !reflect.DeepEqual(res.Report.Strands, []string{"docs"}) {
		t.Errorf("strands = %v", res.Report.Strands)
	}
	sum := status.Summarize(res.Report).ByInstance
	for name, want := range map[string][]string{
		"yarkie": {
			"docs .: missing unit contributing",
			"docs .: missing documents changelog, developer-guide, screenshot",
			"docs .: docs/user-guide.md is still to be written",
			"docs .: README.md lacks a link to docs/user-guide.md",
		},
		"events-calendar": {"docs .: missing units contributing, license", "docs .: missing document readme"},
		"template":        {"docs .: unit contributing is unsynced (latest 1)"},
	} {
		if got := sum[name].Issues; !reflect.DeepEqual(got, want) {
			t.Errorf("%s: issues = %q, want %q", name, got, want)
		}
	}
	yarkie := res.Report.ByInstance["yarkie"].Strands["docs"]
	if got := yarkie.Components["."].Units["license"].Version.State; got != status.StateOwn {
		t.Errorf("state of yarkie's licence = %q", got)
	}
	template := res.Report.ByInstance["template"].Strands["docs"]
	if got := template.NotNeeded["."]; !reflect.DeepEqual(got, []string{"screenshot", "user-guide"}) {
		t.Errorf("not needed = %v", got)
	}
	if !hasWarning(res.Warnings, "template", "docs/readme", "not needed but is there") {
		t.Errorf("warnings = %v", res.Warnings)
	}
}
