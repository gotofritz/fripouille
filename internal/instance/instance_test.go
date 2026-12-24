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
	dir := project(t, "components:\n  tools: { function: cli }\n  ./ui/: { function: spa }\n  .: { function: library }\n")
	f, warnings := instance.Load(dir)
	if len(warnings) != 0 {
		t.Fatalf("warnings = %v", warnings)
	}
	want := map[string]string{"tools": "cli", "ui": "spa", ".": "library"}
	if !f.Exists || !reflect.DeepEqual(f.Components, want) {
		t.Errorf("Load() = %+v, want components %v", f, want)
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
		want    map[string]string
		wantIn  []string
	}{
		{name: "broken yaml", content: "components: [\n", want: map[string]string{}, wantIn: []string{instance.FileName}},
		{name: "unknown key", content: "componets: {}\n", want: map[string]string{}, wantIn: []string{"componets"}},
		{name: "unknown component key", content: "components:\n  ui: { fucntion: spa }\n", want: map[string]string{}, wantIn: []string{"fucntion"}},
		{name: "path leaving the project", content: "components:\n  ../other: { function: cli }\n", want: map[string]string{}, wantIn: []string{"../other"}},
		{name: "absolute path", content: "components:\n  /etc: { function: cli }\n", want: map[string]string{}, wantIn: []string{"/etc"}},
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
	if err := instance.Write(dir, map[string]string{"ui": "spa", "tools": "unknown"}); err != nil {
		t.Fatalf("Write() error = %v", err)
	}
	data, err := os.ReadFile(filepath.Join(dir, instance.FileName))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(data), "# ") {
		t.Errorf("file has no explanatory comment:\n%s", data)
	}
	f, warnings := instance.Load(dir)
	want := map[string]string{"ui": "spa", "tools": "unknown"}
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
