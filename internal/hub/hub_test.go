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

// An instance that waits for its pull request keeps the address; others have
// no such line.
func TestSave_pull(t *testing.T) {
	path := filepath.Join(t.TempDir(), "hub.yml")
	const url = "https://github.com/me/b/pull/1"
	want := map[string]hub.Instance{"a": {Path: "/a"}, "b": {Path: "/b", GitHub: "me/b", Pull: url}}
	if err := hub.Save(path, hub.Hub{Instances: want}); err != nil {
		t.Fatal(err)
	}
	h, err := hub.Load(path)
	if err != nil || !reflect.DeepEqual(h.Instances, want) {
		t.Errorf("Load() = %+v, %v", h.Instances, err)
	}
	if data, _ := os.ReadFile(path); strings.Count(string(data), "pull:") != 1 {
		t.Errorf("hub.yml:\n%s", data)
	}
	if h.PullOf("/b") != url || h.PullOf("/a") != "" || h.PullOf("/c") != "" {
		t.Error("PullOf is wrong")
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

func TestRoot(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home) // Windows
	abs := filepath.Join(t.TempDir(), "work")
	tests := []struct {
		name, root, want string
	}{
		{name: "home-relative", root: "~/work", want: filepath.Join(home, "work")},
		{name: "absolute", root: filepath.ToSlash(abs), want: abs},
		{name: "unset", root: "", want: ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "hub.yml")
			if err := hub.Save(path, hub.Hub{Root: tt.root}); err != nil {
				t.Fatal(err)
			}
			h, err := hub.Load(path)
			if err != nil {
				t.Fatalf("Load() error = %v", err)
			}
			if h.Root != tt.root {
				t.Errorf("Root = %q, want it kept as typed: %q", h.Root, tt.root)
			}
			got, err := h.RootDir()
			if err != nil || got != tt.want {
				t.Errorf("RootDir() = %q, %v; want %q", got, err, tt.want)
			}
		})
	}
}

func TestRoot_relativeIsRefused(t *testing.T) {
	path := filepath.Join(t.TempDir(), "hub.yml")
	if err := os.WriteFile(path, []byte("root: work\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	_, err := hub.Load(path)
	if err == nil || !strings.Contains(err.Error(), "hub.yml") || !strings.Contains(err.Error(), "root") {
		t.Errorf("Load() error = %v, want one naming hub.yml and root", err)
	}
}

func TestRoot_unknownHome(t *testing.T) {
	t.Setenv("HOME", "")
	t.Setenv("USERPROFILE", "")
	t.Setenv("home", "") // Plan 9
	if _, err := (hub.Hub{Root: "~/work"}).RootDir(); err == nil {
		t.Error("RootDir() with no home: want an error")
	}
}

func TestUnits(t *testing.T) {
	path := filepath.Join(t.TempDir(), "hub.yml")
	h := hub.Hub{Units: map[string]hub.Unit{
		"make/go/cli/test": {Versions: map[int]hub.Version{
			1: {From: "timbuktu", Commit: "1c0ffee", Path: "Makefile", Fingerprint: "sha256:c210"},
			2: {From: "fripouille", Commit: "a939817", Path: "mk/go.mk", Fingerprint: "sha256:77de"},
		}},
	}}
	if err := hub.Save(path, h); err != nil {
		t.Fatal(err)
	}
	got, err := hub.Load(path)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if !reflect.DeepEqual(got.Units, h.Units) {
		t.Errorf("units = %+v, want %+v", got.Units, h.Units)
	}
	if n := got.Units["make/go/cli/test"].Latest(); n != 2 {
		t.Errorf("Latest() = %d, want 2", n)
	}
	if n := (hub.Unit{}).Latest(); n != 0 {
		t.Errorf("Latest() of no versions = %d, want 0", n)
	}
	data, _ := os.ReadFile(path)
	if !strings.Contains(string(data), "units:") || strings.Index(string(data), "1:") > strings.Index(string(data), "2:") {
		t.Errorf("units not written in order:\n%s", data)
	}
	if err := hub.Save(path, hub.Hub{}); err != nil {
		t.Fatal(err)
	}
	if data, _ := os.ReadFile(path); strings.Contains(string(data), "units") {
		t.Errorf("empty units written:\n%s", data)
	}
}

func TestUnignore(t *testing.T) {
	h := hub.Hub{Ignored: []string{"~/work/a", "~/work/old-*"}}
	h.Unignore("~/work/old-*")
	if !reflect.DeepEqual(h.Ignored, []string{"~/work/a"}) {
		t.Errorf("Ignored = %v", h.Ignored)
	}
	h.Unignore("~/work/none")
	if len(h.Ignored) != 1 {
		t.Errorf("removing an absent entry changed the list: %v", h.Ignored)
	}
}

func TestHub_instances(t *testing.T) {
	root := t.TempDir()
	h := hub.Hub{Instances: map[string]hub.Instance{
		"web": {Path: filepath.Join(root, "web")}, "mine": {Path: filepath.Join(root, "api") + "/"}, "away": {Path: t.TempDir()},
	}}
	if got, want := h.Under(root), []string{"mine", "web"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Under() = %v, want %v", got, want)
	}
	for dir, want := range map[string]string{"api": "mine", "other": "other"} {
		if got := h.NameOf(filepath.Join(root, dir)); got != want {
			t.Errorf("NameOf(%s) = %q, want %q", dir, got, want)
		}
	}
}

func TestIgnore_noLongerAnInstance(t *testing.T) {
	dir := t.TempDir()
	for name, ignored := range map[string][]string{"new": nil, "on the list already": {dir}} {
		h := hub.Hub{Ignored: ignored, Instances: map[string]hub.Instance{"a": {Path: dir}, "b": {Path: dir + "-b"}}}
		h.Ignore(dir)
		if _, b := h.Instances["b"]; !b || len(h.Instances) != 1 {
			t.Errorf("%s: instances = %v, want b only", name, h.Instances)
		}
		if !reflect.DeepEqual(h.Ignored, []string{dir}) {
			t.Errorf("%s: ignored = %v", name, h.Ignored)
		}
	}
}
