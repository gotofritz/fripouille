package config_test

import (
	"errors"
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
		{name: "empty mapping", path: writeFile(t, "{}\n")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg, err := config.Load(tt.path)
			if err != nil {
				t.Fatalf("Load() error = %v", err)
			}
			if cfg.RootSubpath != "" || cfg.MaxDepth != 2 {
				t.Errorf("Load() = %+v, want defaults (no subpath, depth 2)", cfg)
			}
		})
	}
}

func TestLoad_allSettings(t *testing.T) {
	path := writeFile(t, "root_subpath: main\nmax_depth: 3\n")
	cfg, err := config.Load(path)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if got := cfg; got.RootSubpath != "main" || got.MaxDepth != 3 {
		t.Errorf("Load() = %+v", got)
	}
}

func TestLoad_zeroDepthIsKept(t *testing.T) {
	cfg, err := config.Load(writeFile(t, "max_depth: 0\n"))
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.MaxDepth != 0 {
		t.Errorf("MaxDepth = %d, want 0", cfg.MaxDepth)
	}
}

func TestLoad_errors(t *testing.T) {
	tests := []struct {
		name   string
		path   string
		wantIn []string
	}{
		{name: "settings under survey", path: writeFile(t, "survey:\n  max_depth: 3\n"), wantIn: []string{"survey"}},
		{name: "old ignore setting", path: writeFile(t, "ignore: [archive/]\n"), wantIn: []string{"frip.yml", "ignore", "hub.yml", "ignored"}},
		{name: "old root setting", path: writeFile(t, "root: ~/work\n"), wantIn: []string{"frip.yml", "root", "hub", "frip init"}},
		{name: "unknown key", path: writeFile(t, "max_deph: 3\n"), wantIn: []string{"max_deph"}},
		{name: "negative depth", path: writeFile(t, "max_depth: -1\n"), wantIn: []string{"max_depth"}},
		{name: "wrong type", path: writeFile(t, "max_depth: lots\n"), wantIn: []string{"max_depth"}},
		{name: "invalid yaml", path: writeFile(t, "store: [\n"), wantIn: []string{"frip.yml"}},
		{name: "subpath with a slash", path: writeFile(t, "root_subpath: a/main\n"), wantIn: []string{"root_subpath"}},
		{name: "subpath dot-dot", path: writeFile(t, "root_subpath: ..\n"), wantIn: []string{"root_subpath"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := config.Load(tt.path)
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
	if _, err := config.Load(dir); err == nil {
		t.Fatal("Load() error = nil, want an error for a directory")
	}
}

func TestLoad_store(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home) // Windows

	dir := t.TempDir()
	abs := filepath.Join(t.TempDir(), "store")
	tests := []struct {
		name  string
		store string
		want  string
	}{
		{name: "absolute", store: abs, want: abs},
		{name: "home-relative", store: "~/frip-store", want: filepath.Join(home, "frip-store")},
		{name: "relative to the config file", store: "data", want: filepath.Join(dir, "data")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(dir, "frip.yml")
			if err := os.WriteFile(path, []byte("store: "+filepath.ToSlash(tt.store)+"\n"), 0o600); err != nil {
				t.Fatal(err)
			}
			cfg, err := config.Load(path)
			if err != nil {
				t.Fatalf("Load() error = %v", err)
			}
			if cfg.Store != tt.want {
				t.Errorf("Store = %q, want %q", cfg.Store, tt.want)
			}
		})
	}
}

func TestLoad_storeUnsetByDefault(t *testing.T) {
	cfg, err := config.Load(writeFile(t, "max_depth: 1\n"))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Store != "" {
		t.Errorf("Store = %q, want empty", cfg.Store)
	}
}

func TestLoad_storeErrors(t *testing.T) {
	_, err := config.Load(writeFile(t, "store: [a, b]\n"))
	if err == nil || !strings.Contains(err.Error(), "store") {
		t.Errorf("wrong type: Load() error = %v, want one naming store", err)
	}
	t.Setenv("HOME", "")
	t.Setenv("USERPROFILE", "")
	t.Setenv("home", "") // Plan 9
	_, err = config.Load(writeFile(t, "store: ~/frip\n"))
	if err == nil || !strings.Contains(err.Error(), "store") {
		t.Errorf("unknown home: Load() error = %v, want one naming store", err)
	}
}

func TestOldRoot(t *testing.T) {
	tests := []struct {
		name, content, want string
	}{
		{name: "as typed", content: "root: ~/work\nignore: [x]\n", want: "~/work"},
		{name: "none", content: "max_depth: 1\n", want: ""},
		{name: "not a string", content: "root: [a]\n", want: ""},
		{name: "invalid yaml", content: "root: [\n", want: ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := config.OldRoot(writeFile(t, tt.content)); got != tt.want {
				t.Errorf("OldRoot() = %q, want %q", got, tt.want)
			}
		})
	}
	if got := config.OldRoot(filepath.Join(t.TempDir(), "nope.yml")); got != "" {
		t.Errorf("missing file: OldRoot() = %q", got)
	}
}

func TestLoad_oldRootStillGivesSettings(t *testing.T) {
	abs := filepath.Join(t.TempDir(), "s")
	cfg, err := config.Load(writeFile(t, "root: ~/work\nstore: "+filepath.ToSlash(abs)+"\nmax_depth: 4\n"))
	if !errors.Is(err, config.ErrOldRoot) {
		t.Fatalf("Load() error = %v, want ErrOldRoot", err)
	}
	if cfg.Store != abs || cfg.MaxDepth != 4 {
		t.Errorf("Load() = %+v, want the other settings read", cfg)
	}
}
