package hub_test

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/gotofritz/fripouille/internal/hub"
)

func TestPath(t *testing.T) {
	if got, want := hub.Path("/cfg/fripouille/fripouille.yml"), filepath.Join("/cfg/fripouille", "hub.yml"); got != want {
		t.Errorf("Path() = %q, want %q", got, want)
	}
}

func TestLoad_missingIsEmpty(t *testing.T) {
	h, err := hub.Load(filepath.Join(t.TempDir(), "hub.yml"))
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if len(h.Instances) != 0 || len(h.Ignored) != 0 || h.Instances == nil {
		t.Errorf("Load() = %+v, want empty with a usable map", h)
	}
}

func TestLoad_errorsNameTheFile(t *testing.T) {
	for name, content := range map[string]string{
		"invalid yaml": "instances: [\n",
		"unknown key":  "instancs: {}\n",
	} {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "hub.yml")
			if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
				t.Fatal(err)
			}
			if _, err := hub.Load(path); err == nil || !strings.Contains(err.Error(), path) {
				t.Errorf("Load() error = %v, want one naming %s", err, path)
			}
		})
	}
}

func TestLoad_unreadable(t *testing.T) {
	if _, err := hub.Load(t.TempDir()); err == nil { // a folder is not a file
		t.Error("Load() of a folder: want an error")
	}
}

func TestSaveAndLoad(t *testing.T) {
	path := filepath.Join(t.TempDir(), "fripouille", "hub.yml") // folder created on first write
	h := hub.Hub{Instances: map[string]hub.Instance{
		"b": {Path: "/w/b"},
		"a": {Path: "/w/a", GitHub: "acme/a"},
	}}
	h.Ignore("/w/z")
	h.Ignore("/w/y")
	h.Ignore("/w/z")
	if err := hub.Save(path, h); err != nil {
		t.Fatalf("Save() error = %v", err)
	}
	got, err := hub.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got.Instances, h.Instances) {
		t.Errorf("instances = %+v, want %+v", got.Instances, h.Instances)
	}
	if want := []string{"/w/y", "/w/z"}; !reflect.DeepEqual(got.Ignored, want) {
		t.Errorf("ignored = %v, want %v", got.Ignored, want)
	}
	if !got.IsIgnored("/w/y") || got.IsIgnored("/w/a") {
		t.Error("IsIgnored is wrong")
	}
}

func TestSave_stable(t *testing.T) {
	dir := t.TempDir()
	h := hub.Hub{Instances: map[string]hub.Instance{"b": {Path: "/w/b"}, "a": {Path: "/w/a"}}, Ignored: []string{"/w/z", "/w/y"}}
	first, second := filepath.Join(dir, "1.yml"), filepath.Join(dir, "2.yml")
	if err := hub.Save(first, h); err != nil {
		t.Fatal(err)
	}
	reloaded, err := hub.Load(first)
	if err != nil {
		t.Fatal(err)
	}
	if err := hub.Save(second, reloaded); err != nil {
		t.Fatal(err)
	}
	a, _ := os.ReadFile(first)  //nolint:errcheck // compared below
	b, _ := os.ReadFile(second) //nolint:errcheck // compared below
	if !bytes.Equal(a, b) || len(a) == 0 {
		t.Errorf("saves differ:\n%s\n---\n%s", a, b)
	}
	if !strings.Contains(string(a), "- /w/y\n    - /w/z") && !strings.Contains(string(a), "- /w/y\n  - /w/z") {
		t.Errorf("ignored list not sorted:\n%s", a)
	}
}

func TestSave_failureLeavesNoPartialFile(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "hub.yml")
	if err := os.Mkdir(target, 0o750); err != nil { // cannot be replaced by a file
		t.Fatal(err)
	}
	if err := hub.Save(target, hub.Hub{}); err == nil {
		t.Fatal("Save() over a folder: want an error")
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 {
		t.Errorf("folder holds %d entries, want only the original: %v", len(entries), entries)
	}
}

func TestLoad_emptyFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "hub.yml")
	if err := os.WriteFile(path, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	h, err := hub.Load(path)
	if err != nil || h.Instances == nil {
		t.Errorf("Load(empty) = %+v, %v", h, err)
	}
}

func TestSave_zeroHub(t *testing.T) {
	path := filepath.Join(t.TempDir(), "hub.yml")
	if err := hub.Save(path, hub.Hub{}); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "instances: {}") {
		t.Errorf("zero hub saved as:\n%s", data)
	}
}

func TestSave_folderCannotBeCreated(t *testing.T) {
	file := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := hub.Save(filepath.Join(file, "hub.yml"), hub.Hub{}); err == nil {
		t.Error("Save() under a file: want an error")
	}
}
