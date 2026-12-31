package adopt_test

import (
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestDocs(t *testing.T) {
	e := newEnv(t)
	dir := filepath.Join(e.root, "api")
	write(t, filepath.Join(dir, "CONTRIBUTING.md"), "problem first\n")
	write(t, filepath.Join(dir, "LICENSE"), "MIT\n")
	goCLI(t, dir)
	for name, file := range map[string]string{"contributing": "CONTRIBUTING.md", "license": "LICENSE"} {
		if _, err := e.adoptFrom(t, "docs", dir, name, ""); err != nil {
			t.Fatal(err)
		}
		if got, err := e.store.Version("docs/"+name, 1); err != nil || len(got) != 1 || got[file] == nil {
			t.Errorf("%s: version = %q, %v", name, got, err)
		}
		if got := synced(t, dir, ".", "docs/"+name); got.Version != 1 || got.Path != file {
			t.Errorf("%s: synced = %+v", name, got)
		}
		git(t, dir, "add", "-A")
		git(t, dir, "commit", "-qm", "adopt")
	}
	want := map[string][]byte{"CONTRIBUTING.md": []byte("problem first\n")}
	if got, _ := e.store.Version("docs/contributing", 1); !reflect.DeepEqual(got, want) {
		t.Errorf("version = %q", got)
	}
}

func TestDocs_notAUnit(t *testing.T) {
	e := newEnv(t)
	dir := filepath.Join(e.root, "api")
	goCLI(t, dir)
	if _, err := e.adoptFrom(t, "docs", dir, "readme", ""); err == nil || !strings.Contains(err.Error(), "contributing and license") {
		t.Errorf("error = %v, want one naming the units", err)
	}
	unchanged(t, e, dir)
}
