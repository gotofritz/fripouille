package config_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gotofritz/fripouille/internal/config"
)

func TestDefaultPath(t *testing.T) {
	tests := []struct {
		name string
		xdg  string
		want string
	}{
		{name: "XDG_CONFIG_HOME set", xdg: "/tmp/cfg", want: filepath.Join("/tmp/cfg", "fripouille", "fripouille.yml")},
		{name: "XDG_CONFIG_HOME unset", xdg: "", want: filepath.Join("/home/me", ".config", "fripouille", "fripouille.yml")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			getenv := func(key string) string {
				if key == "XDG_CONFIG_HOME" {
					return tt.xdg
				}
				return ""
			}
			if got := config.DefaultPath(getenv, "/home/me"); got != tt.want {
				t.Errorf("DefaultPath() = %q, want %q", got, tt.want)
			}
		})
	}
}

func writeFile(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "frip.yml")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestLoad_defaults(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "nope.yml")
	tests := []struct {
		name string
		path string
	}{
		{name: "missing default file", path: missing},
		{name: "empty file", path: writeFile(t, "")},
		{name: "no survey section", path: writeFile(t, "{}\n")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg, err := config.Load(tt.path, false)
			if err != nil {
				t.Fatalf("Load() error = %v", err)
			}
			if len(cfg.Survey.Ignore) != 0 || cfg.Survey.RootSubpath != "" || cfg.Survey.MaxDepth != 2 {
				t.Errorf("Load() = %+v, want defaults (no ignore, no subpath, depth 2)", cfg.Survey)
			}
		})
	}
}

func TestLoad_allSettings(t *testing.T) {
	path := writeFile(t, "survey:\n  ignore: [archive/]\n  root_subpath: main\n  max_depth: 3\n")
	cfg, err := config.Load(path, true)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if got := cfg.Survey; len(got.Ignore) != 1 || got.Ignore[0] != "archive/" || got.RootSubpath != "main" || got.MaxDepth != 3 {
		t.Errorf("Load() = %+v", got)
	}
}

func TestLoad_zeroDepthIsKept(t *testing.T) {
	cfg, err := config.Load(writeFile(t, "survey:\n  max_depth: 0\n"), true)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.Survey.MaxDepth != 0 {
		t.Errorf("MaxDepth = %d, want 0", cfg.Survey.MaxDepth)
	}
}

func TestLoad_errors(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "missing.yml")
	tests := []struct {
		name     string
		path     string
		explicit bool
		wantIn   []string
	}{
		{name: "explicit file missing", path: missing, explicit: true, wantIn: []string{missing}},
		{name: "unknown key", path: writeFile(t, "survey:\n  max_deph: 3\n"), explicit: true, wantIn: []string{"max_deph"}},
		{name: "negative depth", path: writeFile(t, "survey:\n  max_depth: -1\n"), explicit: true, wantIn: []string{"max_depth"}},
		{name: "wrong type", path: writeFile(t, "survey:\n  max_depth: lots\n"), explicit: true, wantIn: []string{"max_depth"}},
		{name: "invalid yaml", path: writeFile(t, "survey: [\n"), explicit: false, wantIn: []string{"frip.yml"}},
		{name: "subpath with a slash", path: writeFile(t, "survey:\n  root_subpath: a/main\n"), explicit: true, wantIn: []string{"root_subpath"}},
		{name: "subpath dot-dot", path: writeFile(t, "survey:\n  root_subpath: ..\n"), explicit: true, wantIn: []string{"root_subpath"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := config.Load(tt.path, tt.explicit)
			if err == nil {
				t.Fatal("Load() error = nil, want an error")
			}
			for _, want := range tt.wantIn {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("error %q does not mention %q", err, want)
				}
			}
		})
	}
}

func TestLoad_unreadablePathIsAnErrorEvenWhenImplicit(t *testing.T) {
	dir := t.TempDir() // a directory, not a file
	if _, err := config.Load(dir, false); err == nil {
		t.Fatal("Load() error = nil, want an error for a directory")
	}
}

func TestLoad_root(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home) // Windows

	dir := t.TempDir()
	abs := filepath.Join(t.TempDir(), "work")
	tests := []struct {
		name string
		root string
		want string
	}{
		{name: "absolute", root: abs, want: abs},
		{name: "home-relative", root: "~/work", want: filepath.Join(home, "work")},
		{name: "relative to the config file", root: "work", want: filepath.Join(dir, "work")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(dir, "frip.yml")
			if err := os.WriteFile(path, []byte("survey:\n  root: "+filepath.ToSlash(tt.root)+"\n"), 0o600); err != nil {
				t.Fatal(err)
			}
			cfg, err := config.Load(path, true)
			if err != nil {
				t.Fatalf("Load() error = %v", err)
			}
			if cfg.Survey.Root != tt.want {
				t.Errorf("Root = %q, want %q", cfg.Survey.Root, tt.want)
			}
		})
	}
}

func TestLoad_rootUnsetByDefault(t *testing.T) {
	cfg, err := config.Load(writeFile(t, "survey:\n  max_depth: 1\n"), true)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Survey.Root != "" {
		t.Errorf("Root = %q, want empty", cfg.Survey.Root)
	}
}

func TestLoad_rootWrongType(t *testing.T) {
	_, err := config.Load(writeFile(t, "survey:\n  root: [a, b]\n"), true)
	if err == nil || !strings.Contains(err.Error(), "survey.root") {
		t.Errorf("Load() error = %v, want one naming survey.root", err)
	}
}

func TestLoad_rootHomeUnknown(t *testing.T) {
	t.Setenv("HOME", "")
	t.Setenv("USERPROFILE", "")
	t.Setenv("home", "") // Plan 9
	_, err := config.Load(writeFile(t, "survey:\n  root: ~/work\n"), true)
	if err == nil || !strings.Contains(err.Error(), "survey.root") {
		t.Errorf("Load() error = %v, want one naming survey.root", err)
	}
}
