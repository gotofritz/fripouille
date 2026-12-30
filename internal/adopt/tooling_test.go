package adopt_test

import (
	"path/filepath"
	"reflect"
	"testing"
)

func TestTooling_componentFolder(t *testing.T) {
	e := newEnv(t)
	dir := filepath.Join(e.root, "nutrisho")
	server := filepath.Join(dir, "server")
	write(t, filepath.Join(server, "pyproject.toml"), "[project]\nname = \"x\"\n")
	write(t, filepath.Join(server, "ruff.shared.toml"), "line-length = 100\n")
	write(t, filepath.Join(server, ".ruff.toml"), "extend = \"ruff.shared.toml\"\n")
	goCLI(t, dir)

	res, err := e.adoptFrom(t, "tooling", server, "ruff", "")
	if err != nil {
		t.Fatal(err)
	}
	if res.Unit != "tooling/ruff" || res.Version != 1 {
		t.Errorf("Result = %+v", res)
	}
	want := map[string][]byte{"ruff.shared.toml": []byte("line-length = 100\n")}
	if got, err := e.store.Version("tooling/ruff", 1); err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("version = %q, %v", got, err)
	}
	if got := git(t, e.store.Dir(), "ls-files", "units/tooling"); got != "units/tooling/ruff/1/ruff.shared.toml" {
		t.Errorf("the store has %q", got)
	}
	if got := synced(t, dir, "server", "tooling/ruff"); got.Version != 1 || got.Path != "server/ruff.shared.toml" {
		t.Errorf("synced = %+v", got)
	}
}

func TestTooling_severalFiles(t *testing.T) {
	e := newEnv(t)
	dir := filepath.Join(e.root, "luthor")
	write(t, filepath.Join(dir, "Package.swift"), "x\n")
	write(t, filepath.Join(dir, "swiftlint.shared.yml"), "opt_in_rules: []\n")
	write(t, filepath.Join(dir, ".swiftlint.yml"), "parent_config: swiftlint.shared.yml\n")
	write(t, filepath.Join(dir, "Tests", ".swiftlint.yml"), "disabled_rules: []\n")
	goCLI(t, dir)
	if _, err := e.adoptFrom(t, "tooling", dir, "swiftlint", ""); err != nil {
		t.Fatal(err)
	}
	want := map[string][]byte{"swiftlint.shared.yml": []byte("opt_in_rules: []\n"), "Tests/.swiftlint.yml": []byte("disabled_rules: []\n")}
	if got, err := e.store.Version("tooling/swiftlint", 1); err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("version = %q, %v", got, err)
	}
}
