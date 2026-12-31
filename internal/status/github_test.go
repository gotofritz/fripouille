package status_test

import (
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"

	"github.com/gotofritz/fripouille/internal/fingerprint"
	"github.com/gotofritz/fripouille/internal/gitx"
	"github.com/gotofritz/fripouille/internal/hub"
	"github.com/gotofritz/fripouille/internal/status"
)

// settingsFiles are the files of a github/settings unit.
func settingsFiles() map[string][]byte {
	return map[string][]byte{
		"infra/modules/repository/main.tf": []byte("resource {}\n"),
		"infra/versions.tf":                []byte("terraform {\n  cloud {}\n}\n"),
		"infra/.gitignore":                 []byte(".terraform/\n"),
		".github/workflows/terraform.yml":  []byte("name: Terraform\n"),
	}
}

// repoWith makes a committed instance at dir with files and an instance file.
func repoWith(t *testing.T, dir, instanceFile string, files map[string][]byte) {
	t.Helper()
	write(t, filepath.Join(dir, ".fripouille.yml"), instanceFile)
	for p, c := range files {
		write(t, filepath.Join(dir, p), string(c))
	}
	commit(t, dir)
}

func github(t *testing.T, res status.Result, name string) *status.InstanceStrand {
	t.Helper()
	s := res.Report.ByInstance[name].Strands["github"]
	if s == nil {
		t.Fatalf("%s has no github strand", name)
	}
	return s
}

func settingsUnits(fp string) map[string]hub.Unit {
	return map[string]hub.Unit{"github/settings": {Versions: map[int]hub.Version{1: {Fingerprint: fp}}}}
}

func TestRun_repositoryUnit(t *testing.T) {
	const synced = "components: {}\nsynced:\n  .:\n    github/settings: { version: 1, path: infra/modules/repository/main.tf }\n"
	fp := fingerprint.OfFiles(settingsFiles())
	root := t.TempDir()

	files := settingsFiles()
	files["infra/main.tf"] = []byte("module {}\n")
	repoWith(t, filepath.Join(root, "current"), synced, files)

	files[".github/workflows/terraform.yml"] = []byte("name: Edited\n")
	repoWith(t, filepath.Join(root, "modified"), synced, files)

	// All its strand files belong to the infra component.
	bare := map[string][]byte{"infra/modules/repository/main.tf": []byte("resource {}\n"), "infra/versions.tf": nil}
	repoWith(t, filepath.Join(root, "infraonly"), "components: {}\n", bare)

	res := run(t, status.Options{Root: root, Units: settingsUnits(fp)})
	for name, want := range map[string]status.Version{
		"current":   {State: "current", Synced: 1, Latest: 1},
		"modified":  {State: "modified", Synced: 1, Latest: 1},
		"infraonly": {State: "unsynced", Latest: 1},
	} {
		s := github(t, res, name)
		u, ok := s.Components["."].Units["settings"]
		if !ok || u.Version != want || u.Key != "github/settings" {
			t.Errorf("%s: unit = %+v, %v; want %+v", name, u, ok, want)
		}
		if n := len(s.Components["infra"].Units); n != 0 {
			t.Errorf("%s: infra has %d units, want none", name, n)
		}
		if len(s.MissingUnits) != 0 {
			t.Errorf("%s: missing units = %v", name, s.MissingUnits)
		}
	}
	if got := github(t, res, "current").Components["."].Units["settings"].Fingerprint; got != fp {
		t.Errorf("fingerprint = %q, want %q", got, fp)
	}
	if got := github(t, res, "infraonly").Components["."].Files; got == nil || len(got) != 0 {
		t.Errorf("infraonly . files = %v, want an empty map", got)
	}
	if _, ok := github(t, res, "current").Components["infra"].Files["versions.tf"]; !ok {
		t.Error("infra/versions.tf is not listed under its component")
	}
}

func TestRun_titleUnit(t *testing.T) {
	const file = ".github/workflows/pr-title.yml"
	title := map[string][]byte{file: []byte("name: PR title\n")}
	units := settingsUnits("x")
	units["github/pr-title"] = hub.Unit{Versions: map[int]hub.Version{1: {Fingerprint: fingerprint.OfFiles(title)}}}
	root := t.TempDir()
	repoWith(t, filepath.Join(root, "title"), "components: {}\nsynced:\n  .:\n    github/pr-title: { version: 1, path: "+file+" }\n", title)
	repoWith(t, filepath.Join(root, "settings"), "components: {}\n", settingsFiles())

	res := run(t, status.Options{Root: root, Units: units})
	s := github(t, res, "title")
	u := s.Components["."].Units["pr-title"]
	if u.Version != (status.Version{State: "current", Synced: 1, Latest: 1}) || u.Setup != nil {
		t.Errorf("unit = %+v", u)
	}
	for name, want := range map[string][]string{"title": {"settings"}, "settings": {"pr-title"}} {
		if got := github(t, res, name).MissingUnits["."]; !reflect.DeepEqual(got, want) {
			t.Errorf("%s: missing = %v, want %v", name, got, want)
		}
	}
}

// The languages are the whole repository's, wherever its components are.
func TestRun_languageUnits(t *testing.T) {
	units := map[string]hub.Unit{}
	for _, name := range []string{"audit-go", "audit-javascript", "audit-python"} {
		units["github/"+name] = hub.Unit{Versions: map[int]hub.Version{1: {Fingerprint: "x"}}}
	}
	root := t.TempDir()
	repoWith(t, filepath.Join(root, "nutrisho"), "components: {}\n", map[string][]byte{
		"server/pyproject.toml": nil, "extension/package.json": []byte("{}\n"), "extension/tsconfig.json": []byte("{}\n"),
	})
	repoWith(t, filepath.Join(root, "luthor"), "components: {}\n", map[string][]byte{"Package.swift": nil, ".github/workflows/ci.yml": nil})

	res := run(t, status.Options{Root: root, Units: units})
	if got, want := github(t, res, "nutrisho").MissingUnits, (map[string][]string{".": {"audit-javascript", "audit-python"}}); !reflect.DeepEqual(got, want) {
		t.Errorf("nutrisho: missing = %v, want %v", got, want)
	}
	if got := github(t, res, "luthor").MissingUnits; len(got) != 0 {
		t.Errorf("luthor: missing = %v, want none", got)
	}
}

func TestRun_releaseUnits(t *testing.T) {
	units := map[string]hub.Unit{}
	for _, name := range []string{"release-extension", "release-go", "release-python", "release-swift"} {
		units["github/"+name] = hub.Unit{Versions: map[int]hub.Version{1: {Fingerprint: "x"}}}
	}
	root := t.TempDir()
	repoWith(t, filepath.Join(root, "luthor"), "components:\n  .: { function: app }\n", map[string][]byte{"Package.swift": nil})
	repoWith(t, filepath.Join(root, "kit"), "components:\n  .: { function: library }\n", map[string][]byte{"Package.swift": nil, ".github/workflows/ci.yml": nil})
	extension := map[string][]byte{"package.json": []byte("{}\n"), "tsconfig.json": []byte("{}\n"), "wxt.config.ts": nil}
	repoWith(t, filepath.Join(root, "anklipper"), "components: {}\n", extension)
	both := map[string][]byte{"server/pyproject.toml": nil, ".github/workflows/ci.yml": nil}
	for name, content := range extension {
		both["extension/"+name] = content
	}
	repoWith(t, filepath.Join(root, "nutrisho"), "components: {}\nnot_needed: { .: [github/release-extension, github/release-python] }\n", both)

	res := run(t, status.Options{Root: root, Units: units})
	for name, want := range map[string][]string{"luthor": {"release-swift"}, "kit": nil, "anklipper": {"release-extension"}, "nutrisho": nil} {
		if got := github(t, res, name).MissingUnits["."]; !reflect.DeepEqual(got, want) {
			t.Errorf("%s: missing = %v, want %v", name, got, want)
		}
	}
}

func TestRun_retryUnit(t *testing.T) {
	const ci, mac, linux = ".github/workflows/ci.yml", "on: push\njobs:\n  t: { runs-on: macos-latest }\n", "on: push\njobs:\n  t: { runs-on: ubuntu-latest }\n"
	units := map[string]hub.Unit{"github/retry": {Versions: map[int]hub.Version{1: {Fingerprint: "x"}}}}
	root := t.TempDir()
	repoWith(t, filepath.Join(root, "timbuktu"), "components: {}\n", map[string][]byte{ci: []byte(mac)})
	repoWith(t, filepath.Join(root, "yarkie"), "components: {}\n", map[string][]byte{ci: []byte(linux)})
	repoWith(t, filepath.Join(root, "without"), "components: {}\nnot_needed:\n  .: [github/retry]\n", map[string][]byte{ci: []byte(mac)})
	repoWith(t, filepath.Join(root, "moved"), "components: {}\n", map[string][]byte{ci: []byte(linux), ".github/workflows/retry.yml": []byte("x\n")})

	res := run(t, status.Options{Root: root, Units: units})
	if got, want := github(t, res, "timbuktu").MissingUnits, (map[string][]string{".": {"retry"}}); !reflect.DeepEqual(got, want) {
		t.Errorf("timbuktu: missing = %v, want %v", got, want)
	}
	for _, name := range []string{"yarkie", "without", "moved"} {
		if got := github(t, res, name).MissingUnits; len(got) != 0 {
			t.Errorf("%s: missing = %v, want none", name, got)
		}
	}
	if u := github(t, res, "moved").Components["."].Units["retry"]; u.Version.State != status.StateUnsynced {
		t.Errorf("moved: unit = %+v, want it reported as before", u)
	}
}

func TestRun_missingRepositoryUnit(t *testing.T) {
	root := t.TempDir()
	repoWith(t, filepath.Join(root, "luthor"), "components: {}\n", map[string][]byte{"infra/repository.tf": []byte("x\n")})
	repoWith(t, filepath.Join(root, "yarkie"), "components: {}\n", map[string][]byte{"README.md": []byte("x\n")})
	repoWith(t, filepath.Join(root, "events-calendar"), "components: {}\nnot_needed:\n  .: [github/settings]\n", map[string][]byte{"README.md": []byte("x\n")})

	res := run(t, status.Options{Root: root, Units: settingsUnits("x")})
	want := map[string][]string{".": {"settings"}}
	for _, name := range []string{"luthor", "yarkie"} {
		s := github(t, res, name)
		if !reflect.DeepEqual(s.MissingUnits, want) || len(s.NotNeeded) != 0 {
			t.Errorf("%s: missing = %v, not needed = %v; want %v and none", name, s.MissingUnits, s.NotNeeded, want)
		}
	}
	s := github(t, res, "events-calendar")
	if len(s.MissingUnits) != 0 || !reflect.DeepEqual(s.NotNeeded, want) {
		t.Errorf("events-calendar: missing = %v, not needed = %v; want none and %v", s.MissingUnits, s.NotNeeded, want)
	}
	if got := res.Report.ByStrand["github"].Without; !reflect.DeepEqual(got, []string{"events-calendar", "yarkie"}) {
		t.Errorf("without = %v, want the two with no file of the strand", got)
	}

	sum := status.Summarize(res.Report)
	if got := sum.ByInstance["yarkie"].Issues; !reflect.DeepEqual(got, []string{"github .: missing unit settings"}) {
		t.Errorf("yarkie issues = %q", got)
	}
	if got := sum.ByInstance["events-calendar"].Issues; len(got) != 0 {
		t.Errorf("events-calendar issues = %q, want none", got)
	}

	res = run(t, status.Options{Root: root})
	if s := res.Report.ByInstance["yarkie"].Strands["github"]; s != nil {
		t.Errorf("no version in the hub: yarkie = %+v, want nothing", s)
	}
}

func TestRun_notNeededMakeUnit(t *testing.T) {
	root := t.TempDir()
	units := map[string]hub.Unit{"make/go": {Versions: map[int]hub.Version{1: {Fingerprint: "x"}}}}
	repoWith(t, filepath.Join(root, "a"), "components: {}\nnot_needed:\n  tools: [make/go]\n", map[string][]byte{
		"tools/go.mod": nil, "tools/Makefile": []byte(goMakefile),
	})
	repoWith(t, filepath.Join(root, "b"), "components: {}\nnot_needed:\n  .: [make/go]\n", map[string][]byte{
		"go.mod": nil, "Makefile": []byte("include mk/go.mk\n"), "mk/go.mk": []byte("test:\n\tgo test\n"),
	})
	res := run(t, status.Options{Root: root, Units: units})
	a := res.Report.ByInstance["a"].Strands["make"]
	if len(a.MissingUnits) != 0 || !reflect.DeepEqual(a.NotNeeded, map[string][]string{"tools": {"go"}}) {
		t.Errorf("a: missing = %v, not needed = %v", a.MissingUnits, a.NotNeeded)
	}
	b := res.Report.ByInstance["b"].Strands["make"]
	if len(b.NotNeeded) != 0 || b.Components["."].Units["go"].Version.State != "unsynced" {
		t.Errorf("b = %+v, want go reported as if not declared", b)
	}
	if len(res.Warnings) != 1 || !strings.Contains(res.Warnings[0], "b/.: make/go is declared as not needed but is there") {
		t.Errorf("warnings = %q, want one about b's make/go", res.Warnings)
	}
}

func TestRun_unitWithLink(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("links need a privilege on Windows")
	}
	files := map[string][]byte{"go.mk": []byte("test:\n\tgo test\n"), "go/tools": gitx.Link("../../tools")}
	dir := filepath.Join(t.TempDir(), "api")
	if err := gitx.WriteFile(filepath.Join(dir, "mk", "go", "tools"), files["go/tools"]); err != nil {
		t.Fatal(err)
	}
	repoWith(t, dir, "components: {}\nsynced:\n  .:\n    make/go: { version: 1, path: mk/go.mk }\n",
		map[string][]byte{"mk/go.mk": files["go.mk"], "go.mod": []byte("module x\n")})
	units := map[string]hub.Unit{"make/go": {Versions: map[int]hub.Version{1: {Fingerprint: fingerprint.OfFiles(files)}}}}
	res := run(t, status.Options{Root: filepath.Dir(dir), Units: units})
	if got := res.Report.ByInstance["api"].Strands["make"].Components["."].Units["go"].Version.State; got != "current" {
		t.Errorf("state = %q, want current", got)
	}
}
