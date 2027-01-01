package instance_test

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/gotofritz/fripouille/internal/instance"
)

func project(t *testing.T, content string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, instance.FileName), []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestLoad_missingFile(t *testing.T) {
	f, warnings := instance.Load(t.TempDir())
	if f.Exists || len(f.Components) != 0 || len(warnings) != 0 {
		t.Errorf("Load() = %+v, %v; want empty, not existing, no warnings", f, warnings)
	}
}

func TestLoad_components(t *testing.T) {
	dir := project(t, "components:\n  tools: { tags: [cli, htmx] }\n  ./ui/: { tags: [] }\n  .: {}\n  infra:\n")
	f, warnings := instance.Load(dir)
	if len(warnings) != 0 {
		t.Fatalf("warnings = %v", warnings)
	}
	want := map[string][]string{"tools": {"cli", "htmx"}, "ui": {}, ".": nil, "infra": nil}
	if !f.Exists || !reflect.DeepEqual(f.Components, want) {
		t.Errorf("Load() = %+v, want components %v", f, want)
	}
}

func TestLoad_functions(t *testing.T) {
	f, warnings := instance.Load(project(t, `components:
  cli: { function: cli }
  app: { function: app }
  ext: { function: browser-extension }
  django: { function: django-app }
  fastapi: { function: fastapi-app }
  spa: { function: spa }
  infra: { function: unknown }
  both: { function: cli, tags: [htmx] }
  new: { tags: [cli] }
synced:
  cli: { make/go: { version: 3, path: mk/go.mk } }
not_needed:
  app: [make/test]
`))
	want := map[string][]string{
		"cli": {"cli"}, "app": {"app"}, "ext": {"browser-extension"}, "django": {"django"}, "fastapi": {"fastapi"},
		"spa": nil, "infra": nil, "both": {"htmx"}, "new": {"cli"},
	}
	if !reflect.DeepEqual(f.Components, want) {
		t.Errorf("components = %#v, want %#v", f.Components, want)
	}
	if f.Synced["cli"]["make/go"].Version != 3 || len(f.NotNeeded["app"]) != 1 {
		t.Errorf("synced = %v, not needed = %v: want both read", f.Synced, f.NotNeeded)
	}
	if len(warnings) != 1 || !strings.Contains(warnings[0], "tags") || !strings.Contains(warnings[0], "function") {
		t.Errorf("warnings = %q, want one saying that tags replaces function", warnings)
	}
}

func TestLoad_emptyFile(t *testing.T) {
	f, warnings := instance.Load(project(t, ""))
	if !f.Exists || len(f.Components) != 0 || len(warnings) != 0 {
		t.Errorf("Load() = %+v, %v", f, warnings)
	}
}

func TestLoad_problems(t *testing.T) {
	tests := []struct {
		name    string
		content string
		want    map[string][]string
		wantIn  []string
	}{
		{name: "broken yaml", content: "components: [\n", want: map[string][]string{}, wantIn: []string{instance.FileName}},
		{name: "unknown key", content: "componets: {}\n", want: map[string][]string{}, wantIn: []string{"componets"}},
		{name: "unknown component key", content: "components:\n  ui: { tasg: [cli] }\n", want: map[string][]string{}, wantIn: []string{"tasg"}},
		{name: "path leaving the project", content: "components:\n  ../other: { tags: [cli] }\n", want: map[string][]string{}, wantIn: []string{"../other"}},
		{name: "absolute path", content: "components:\n  /etc: { tags: [cli] }\n", want: map[string][]string{}, wantIn: []string{"/etc"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f, warnings := instance.Load(project(t, tt.content))
			if !reflect.DeepEqual(f.Components, tt.want) {
				t.Errorf("components = %v, want %v", f.Components, tt.want)
			}
			if len(warnings) != 1 {
				t.Fatalf("warnings = %v, want one", warnings)
			}
			for _, s := range tt.wantIn {
				if !strings.Contains(warnings[0], s) {
					t.Errorf("warning %q does not name %q", warnings[0], s)
				}
			}
		})
	}
}

func TestLoad_unreadable(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, instance.FileName), 0o750); err != nil { // a folder cannot be read as a file
		t.Fatal(err)
	}
	f, warnings := instance.Load(dir)
	if len(f.Components) != 0 || len(warnings) != 1 || !strings.Contains(warnings[0], instance.FileName) {
		t.Errorf("Load() = %+v, %v", f, warnings)
	}
}

func TestWrite_roundTrip(t *testing.T) {
	dir := t.TempDir()
	if err := instance.Write(dir, map[string][]string{"ui": {"cli", "htmx"}, "tools": {}}); err != nil {
		t.Fatalf("Write() error = %v", err)
	}
	data, err := os.ReadFile(filepath.Join(dir, instance.FileName))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(data), "# ") {
		t.Errorf("file has no explanatory comment:\n%s", data)
	}
	if want := "components:\n  tools: {}\n  ui: { tags: [cli, htmx] }\n"; !strings.HasSuffix(string(data), want) {
		t.Errorf("file =\n%s\nwant it to end in\n%s", data, want)
	}
	f, warnings := instance.Load(dir)
	want := map[string][]string{"ui": {"cli", "htmx"}, "tools": nil}
	if len(warnings) != 0 || !reflect.DeepEqual(f.Components, want) {
		t.Errorf("Load() after Write() = %+v, %v", f, warnings)
	}
}

func TestWrite_refusesToOverwrite(t *testing.T) {
	dir := project(t, "components: {}\n")
	if err := instance.Write(dir, nil); err == nil {
		t.Error("Write() over an existing file: want an error")
	}
}

func TestLoad_synced(t *testing.T) {
	dir := project(t, "components: {}\nsynced:\n  .:\n    make/go/cli/test: { version: 3, path: Makefile }\n  ui:\n    make/typescript/spa/lint: { version: 1, path: Makefile, mode: local }\n")
	f, warnings := instance.Load(dir)
	if len(warnings) != 0 {
		t.Fatalf("warnings = %v", warnings)
	}
	want := map[string]map[string]instance.Synced{
		".":  {"make/go/cli/test": {Version: 3, Path: "Makefile", Mode: instance.Managed}},
		"ui": {"make/typescript/spa/lint": {Version: 1, Path: "Makefile", Mode: instance.Local}},
	}
	if !reflect.DeepEqual(f.Synced, want) {
		t.Errorf("Synced = %+v, want %+v", f.Synced, want)
	}
}

func TestLoad_syncedProblems(t *testing.T) {
	for name, content := range map[string]string{
		"unknown mode": "synced:\n  .:\n    make/go/cli/test: { version: 3, path: Makefile, mode: sometimes }\n",
		"unknown key":  "synced:\n  .:\n    make/go/cli/test: { version: 3, pth: Makefile }\n",
	} {
		t.Run(name, func(t *testing.T) {
			_, warnings := instance.Load(project(t, content))
			if len(warnings) == 0 {
				t.Error("no warning")
			}
		})
	}
}

func TestSetSynced(t *testing.T) {
	dir := t.TempDir()
	if err := instance.Write(dir, map[string][]string{".": {"cli"}}); err != nil {
		t.Fatal(err)
	}
	for _, v := range []int{1, 2} {
		if err := instance.SetSynced(dir, ".", "make/go/cli/test", instance.Synced{Version: v, Path: "Makefile"}); err != nil {
			t.Fatalf("SetSynced() error = %v", err)
		}
	}
	if err := instance.SetSynced(dir, "ui", "make/typescript/spa/lint", instance.Synced{Version: 1, Path: "Makefile", Mode: instance.Seeded}); err != nil {
		t.Fatal(err)
	}
	f, warnings := instance.Load(dir)
	if len(warnings) != 0 {
		t.Fatalf("warnings = %v", warnings)
	}
	if got := f.Synced["."]["make/go/cli/test"]; got.Version != 2 || got.Mode != instance.Managed {
		t.Errorf("synced . = %+v, want version 2, managed", got)
	}
	if got := f.Synced["ui"]["make/typescript/spa/lint"]; got.Mode != instance.Seeded {
		t.Errorf("synced ui = %+v", got)
	}
	if !reflect.DeepEqual(f.Components["."], []string{"cli"}) {
		t.Errorf("components lost: %v", f.Components)
	}
	data, _ := os.ReadFile(filepath.Join(dir, instance.FileName))
	if !strings.HasPrefix(string(data), "# Created by frip") {
		t.Errorf("comment lost:\n%s", data)
	}
	if err := instance.SetSynced(t.TempDir(), ".", "k", instance.Synced{Version: 1}); err == nil {
		t.Error("SetSynced() without an instance file: want an error")
	}
	bad := project(t, "components: [\n")
	if err := instance.SetSynced(bad, ".", "k", instance.Synced{Version: 1}); err == nil {
		t.Error("SetSynced() on invalid YAML: want an error")
	}
}

func TestParseAndWithSynced(t *testing.T) {
	data := []byte("# keep me\ncomponents:\n  .: { tags: [cli] }\nsynced:\n  .:\n    make/go: { version: 3, path: mk/go.mk }\n")
	f, warnings := instance.Parse(data)
	if len(warnings) != 0 || f.Synced["."]["make/go"].Version != 3 || !f.Exists {
		t.Fatalf("Parse() = %+v, %v", f, warnings)
	}
	out, err := instance.WithSynced(data, ".", "make/go", instance.Synced{Version: 4, Path: "mk/go.mk"})
	if err != nil {
		t.Fatal(err)
	}
	f, _ = instance.Parse(out)
	if f.Synced["."]["make/go"].Version != 4 || !reflect.DeepEqual(f.Components["."], []string{"cli"}) || !strings.HasPrefix(string(out), "# keep me") {
		t.Errorf("WithSynced() =\n%s", out)
	}
	if _, err := instance.WithSynced([]byte("[\n"), ".", "k", instance.Synced{}); err == nil {
		t.Error("WithSynced on broken YAML succeeded")
	}
	if _, w := instance.Parse([]byte("[\n")); len(w) == 0 {
		t.Error("Parse on broken YAML gave no warning")
	}
}

func TestFind(t *testing.T) {
	dir := t.TempDir()
	if err := instance.Write(dir, map[string][]string{".": {"cli"}}); err != nil {
		t.Fatal(err)
	}
	deep := filepath.Join(dir, "a", "b")
	if err := os.MkdirAll(deep, 0o755); err != nil {
		t.Fatal(err)
	}
	if got, ok := instance.Find(deep); !ok || got != dir {
		t.Errorf("Find(%s) = %q, %v, want %q", deep, got, ok, dir)
	}
	if _, ok := instance.Find(t.TempDir()); ok {
		t.Error("Find outside an instance succeeded")
	}
}

func TestNotNeeded(t *testing.T) {
	data := []byte("components: {}\nnot_needed:\n  .: [github/settings] # private\n  tools/: [make/go, make/common]\n  ../x: [make/go]\n")
	f, warnings := instance.Parse(data)
	want := map[string][]string{".": {"github/settings"}, "tools": {"make/go", "make/common"}}
	if !reflect.DeepEqual(f.NotNeeded, want) {
		t.Errorf("NotNeeded = %v, want %v", f.NotNeeded, want)
	}
	if len(warnings) != 1 || !strings.Contains(warnings[0], "not_needed") || !strings.Contains(warnings[0], "../x") {
		t.Errorf("warnings = %q, want one about ../x", warnings)
	}
	out, err := instance.WithSynced(data, ".", "make/go", instance.Synced{Version: 1, Path: "mk/go.mk"})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(out), ".: [github/settings] # private") {
		t.Errorf("WithSynced() lost the entry:\n%s", out)
	}
}

func TestWithNotNeeded(t *testing.T) {
	for name, c := range map[string]struct{ in, want string }{
		"first":       {"# mine\ncomponents: {} # none\n", "# mine\ncomponents: {} # none\nnot_needed:\n  .: [github/pr-title]\n"},
		"empty file":  {"", "not_needed:\n  .: [github/pr-title]\n"},
		"other unit":  {"not_needed:\n  .: [github/settings] # private\n", "not_needed:\n  .: [github/settings, github/pr-title] # private\n"},
		"block list":  {"not_needed:\n  .:\n    - github/settings # private\n", "not_needed:\n  .:\n    - github/settings # private\n    - github/pr-title\n"},
		"other place": {"not_needed:\n  ui: [make/go]\n", "not_needed:\n  ui: [make/go]\n  .: [github/pr-title]\n"},
		"there":       {"not_needed:\n  .: [github/pr-title]\n", "not_needed:\n  .: [github/pr-title]\n"},
		"no list yet": {"not_needed:\n  .:\n", "not_needed:\n  .: [github/pr-title]\n"},
	} {
		got, err := instance.WithNotNeeded([]byte(c.in), ".", "github/pr-title")
		if err != nil || string(got) != c.want {
			t.Errorf("%s: got %q, %v; want %q", name, got, err, c.want)
		}
	}
	if _, err := instance.WithNotNeeded([]byte("a: ["), ".", "github/pr-title"); err == nil {
		t.Error("no error for a broken file")
	}
}

func TestNotRequired(t *testing.T) {
	data := []byte("components: {}\nnot_required: [hugo.yaml] # its weekly pull request starts no checks\n")
	f, warnings := instance.Parse(data)
	if len(warnings) != 0 || !reflect.DeepEqual(f.NotRequired, []string{"hugo.yaml"}) {
		t.Errorf("NotRequired = %v, warnings %v", f.NotRequired, warnings)
	}
	out, err := instance.WithSynced(data, ".", "make/go", instance.Synced{Version: 1, Path: "mk/go.mk"})
	if err != nil || !strings.Contains(string(out), "not_required: [hugo.yaml] # its weekly") {
		t.Errorf("after an edit: %s, %v", out, err)
	}
}
