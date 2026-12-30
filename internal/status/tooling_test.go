package status_test

import (
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/gotofritz/fripouille/internal/hub"
	"github.com/gotofritz/fripouille/internal/status"
)

const (
	pyProject = "[project]\nname = \"x\"\n"
	ruffLine  = `extend = "ruff.shared.toml"`
)

func TestRun_tooling(t *testing.T) {
	root := t.TempDir()
	repoWith(t, filepath.Join(root, "nutrisho"), "components: {}\n", map[string][]byte{
		"server/pyproject.toml": []byte(pyProject), "server/x.py": []byte("x = 1\n"),
		"server/.ruff.toml": []byte("line-length = 100\n"), "server/ruff.shared.toml": []byte("x\n"),
		"extension/package.json": []byte("{}\n"), "extension/tsconfig.json": []byte("{}\n"),
	})
	repoWith(t, filepath.Join(root, "miyagi"), "components: {}\n", map[string][]byte{
		"pyproject.toml": []byte(pyProject), ".ruff.toml": []byte(ruffLine + "\n"), "ruff.shared.toml": []byte("x\n"),
	})
	repoWith(t, filepath.Join(root, "half-moved"), "components: {}\n", map[string][]byte{
		"pyproject.toml": []byte(pyProject + "[tool.ruff]\nline-length = 100\n"), "ruff.shared.toml": []byte("x\n"),
	})
	repoWith(t, filepath.Join(root, "music-tools"), "components: {}\n", map[string][]byte{"pyproject.toml": []byte(pyProject + "[tool.ruff]\nline-length = 100\n")})
	repoWith(t, filepath.Join(root, "yarkie"), "components: {}\nnot_needed: { tools: [tooling/ruff] }\n", map[string][]byte{"tools/pyproject.toml": []byte(pyProject)})
	repoWith(t, filepath.Join(root, "timbuktu"), "components: {}\n", map[string][]byte{"go.mod": []byte("module x\n"), "main.go": []byte("package main\n")})
	repoWith(t, filepath.Join(root, "luthor"), "components: {}\n", map[string][]byte{"Package.swift": []byte("x\n")})

	units := map[string]hub.Unit{}
	for _, name := range []string{"ruff", "golangci-lint"} {
		units["tooling/"+name] = hub.Unit{Versions: map[int]hub.Version{1: {Fingerprint: "x"}}}
	}
	res := run(t, status.Options{Root: root, Units: units, Strands: strandsNamed("tooling")})
	if !reflect.DeepEqual(res.Report.Strands, []string{"tooling"}) || len(res.Warnings) != 0 {
		t.Errorf("strands = %v, warnings = %v", res.Report.Strands, res.Warnings)
	}
	server := res.Report.ByInstance["nutrisho"].Strands["tooling"].Components["server"]
	if _, unit := server.Units["ruff"]; len(server.Files) != 2 || !unit {
		t.Errorf("server = %+v", server)
	}
	for name, want := range map[string]map[string][]string{
		"nutrisho": {}, "miyagi": {}, "half-moved": {}, "yarkie": {},
		"music-tools": {".": {"ruff"}},
		"timbuktu":    {".": {"golangci-lint"}},
	} {
		is := res.Report.ByInstance[name].Strands["tooling"]
		if is == nil {
			t.Errorf("%s: no tooling in the report", name)
			continue
		}
		if len(is.MissingUnits) != len(want) || !reflect.DeepEqual(is.MissingUnits["."], want["."]) {
			t.Errorf("%s: missing = %v, want %v", name, is.MissingUnits, want)
		}
	}
	if is := res.Report.ByInstance["luthor"].Strands["tooling"]; is != nil {
		t.Errorf("luthor has %+v, want nothing about tooling", is)
	}
	sum := status.Summarize(res.Report).ByInstance
	for name, want := range map[string]string{
		"nutrisho":   "tooling server: server/.ruff.toml lacks " + ruffLine,
		"miyagi":     "",
		"half-moved": "tooling .: .ruff.toml lacks " + ruffLine,
	} {
		var got []string
		for _, issue := range sum[name].Issues {
			if strings.Contains(issue, "lacks") {
				got = append(got, issue)
			}
		}
		if strings.Join(got, "\n") != want {
			t.Errorf("%s: issues = %q, want %q", name, got, want)
		}
	}
}

// A repository without a Makefile is not told about missing includes.
func TestRun_makeWithoutFiles(t *testing.T) {
	root := t.TempDir()
	repoWith(t, filepath.Join(root, "api"), "components: {}\n", map[string][]byte{"go.mod": []byte("module x\n")})
	units := map[string]hub.Unit{"make/go": {Versions: map[int]hub.Version{1: {Fingerprint: "x"}}}}
	res := run(t, status.Options{Root: root, Units: units, Strands: strandsNamed("make")})
	if is := res.Report.ByInstance["api"].Strands["make"]; is != nil {
		t.Errorf("make = %+v, want nothing", is)
	}
}

func TestRun_toolingSwiftAndTypeScript(t *testing.T) {
	root := t.TempDir()
	const functions = "components:\n  extension: { function: browser-extension }\n"
	repoWith(t, filepath.Join(root, "nutrisho"), functions, map[string][]byte{
		"extension/package.json": []byte("{}\n"), "extension/tsconfig.json": []byte("{}\n"), "extension/wxt.config.ts": []byte("x\n"),
	})
	repoWith(t, filepath.Join(root, "luthor"), "components: {}\n", map[string][]byte{
		"Package.swift": []byte("x\n"), ".swiftlint.yml": []byte("included: [Sources]\n"),
		"swiftlint.shared.yml": []byte("x\n"), "Tests/.swiftlint.yml": []byte("x\n"),
	})
	units := map[string]hub.Unit{}
	for _, name := range []string{"browser-extension", "eslint", "typescript", "swiftlint", "swift-format", "ruff"} {
		units["tooling/"+name] = hub.Unit{Versions: map[int]hub.Version{1: {Fingerprint: "x"}}}
	}
	res := run(t, status.Options{Root: root, Units: units, Strands: strandsNamed("tooling")})
	for name, want := range map[string]map[string][]string{
		"nutrisho": {"extension": {"browser-extension", "eslint", "typescript"}},
		"luthor":   {".": {"swift-format"}},
	} {
		if got := res.Report.ByInstance[name].Strands["tooling"].MissingUnits; !reflect.DeepEqual(got, want) {
			t.Errorf("%s: missing = %v, want %v", name, got, want)
		}
	}
	got := strings.Join(status.Summarize(res.Report).ByInstance["luthor"].Issues, "\n")
	if !strings.Contains(got, ".swiftlint.yml lacks parent_config: swiftlint.shared.yml") {
		t.Errorf("issues = %s", got)
	}
}
