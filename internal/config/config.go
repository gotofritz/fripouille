// Package config locates, loads and validates frip's user config file.
package config

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"go.yaml.in/yaml/v3"
)

// ErrOldRoot marks a config that still has a root setting. Load still
// returns the other settings with it, for frip init.
var ErrOldRoot = errors.New("root has moved to the hub's root")

// DefaultMaxDepth is how many levels below each child of the root discovery
// searches when the config does not say.
const DefaultMaxDepth = 2

// Config is the validated content of fripouille.yml. Its settings sit at the
// top level of the file because every command shares them.
type Config struct {
	// Store is the store folder from config, as an absolute path; empty
	// when unset.
	Store       string
	RootSubpath string
	MaxDepth    int
}

// rawConfig keeps each value as a node, so a type error can name its key.
type rawConfig struct {
	Store yaml.Node `yaml:"store"`
	// Root and Ignore are no longer settings; they are kept only to name
	// them in an error.
	Root        yaml.Node `yaml:"root"`
	Ignore      yaml.Node `yaml:"ignore"`
	RootSubpath yaml.Node `yaml:"root_subpath"`
	MaxDepth    yaml.Node `yaml:"max_depth"`
}

// DefaultPath returns $XDG_CONFIG_HOME/fripouille/fripouille.yml, or
// <home>/.config/fripouille/fripouille.yml when XDG_CONFIG_HOME is unset or
// empty.
func DefaultPath(getenv func(string) string, home string) string {
	base := getenv("XDG_CONFIG_HOME")
	if base == "" {
		base = filepath.Join(home, ".config")
	}
	return filepath.Join(base, "fripouille", "fripouille.yml")
}

// Load reads the config at path. A missing file gives the defaults. Only
// frip init ever writes this file.
func Load(path string) (Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return defaults(), nil
		}
		return Config{}, fmt.Errorf("config %s: %w", path, err)
	}

	var raw rawConfig
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	if err := dec.Decode(&raw); err != nil && !errors.Is(err, io.EOF) {
		return Config{}, fmt.Errorf("config %s: %w", path, err)
	}

	if raw.Ignore.Kind != 0 {
		return Config{}, fmt.Errorf("config %s: ignore has moved to the ignored list in the store's hub.yml: list absolute or ~/ paths there", path)
	}
	cfg := defaults()
	fields := []struct {
		key  string
		node yaml.Node
		dst  any
	}{
		{"store", raw.Store, &cfg.Store},
		{"root_subpath", raw.RootSubpath, &cfg.RootSubpath},
		{"max_depth", raw.MaxDepth, &cfg.MaxDepth},
	}
	for _, f := range fields {
		if f.node.Kind == 0 { // key absent
			continue
		}
		if err := f.node.Decode(f.dst); err != nil {
			return Config{}, fmt.Errorf("config %s: %s: %w", path, f.key, err)
		}
	}
	if err := cfg.validate(); err != nil {
		return Config{}, fmt.Errorf("config %s: %w", path, err)
	}
	store, err := resolvePath(cfg.Store, filepath.Dir(path))
	if err != nil {
		return Config{}, fmt.Errorf("config %s: store: %w", path, err)
	}
	cfg.Store = store
	if raw.Root.Kind != 0 {
		return cfg, fmt.Errorf("config %s: %w: run frip init to record it there, then delete the root: line", path, ErrOldRoot)
	}
	return cfg, nil
}

// OldRoot returns the root setting of the config at path as typed, or ""
// when there is none or the file cannot be read. frip init uses it to
// offer the root that the config used to hold.
func OldRoot(path string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	var raw struct {
		Root string `yaml:"root"`
	}
	if yaml.Unmarshal(data, &raw) != nil {
		return ""
	}
	return raw.Root
}

// resolvePath makes a config path absolute: "~/" is the home directory and
// a relative path is relative to the config file's folder.
func resolvePath(p, configDir string) (string, error) {
	switch {
	case p == "":
		return "", nil
	case p == "~" || strings.HasPrefix(p, "~/"):
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		return filepath.Join(home, strings.TrimPrefix(p, "~")), nil
	case filepath.IsAbs(p):
		return filepath.Clean(p), nil
	default:
		return filepath.Abs(filepath.Join(configDir, p))
	}
}

func defaults() Config {
	return Config{MaxDepth: DefaultMaxDepth}
}

func (c Config) validate() error {
	if c.MaxDepth < 0 {
		return fmt.Errorf("max_depth must be 0 or more, got %d", c.MaxDepth)
	}
	sub := c.RootSubpath
	if sub == "." || sub == ".." || strings.ContainsAny(sub, `/\`) {
		return fmt.Errorf("root_subpath must be a single folder name, got %q", sub)
	}
	return nil
}
