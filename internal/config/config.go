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

// DefaultMaxDepth is how many levels below each child of the root discovery
// searches when the config does not say.
const DefaultMaxDepth = 2

// Config is the validated content of fripouille.yml. Its settings sit at the
// top level of the file because every command shares them.
type Config struct {
	// Root is the root from config, as an absolute path; empty when unset.
	Root        string
	Ignore      []string
	RootSubpath string
	MaxDepth    int
}

// rawConfig keeps each value as a node, so a type error can name its key.
type rawConfig struct {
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

// Load reads the config at path. explicit says the path came from --config:
// then a missing file is an error, while a missing default file gives the
// defaults.
func Load(path string, explicit bool) (Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if !explicit && errors.Is(err, fs.ErrNotExist) {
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

	cfg := defaults()
	fields := []struct {
		key  string
		node yaml.Node
		dst  any
	}{
		{"root", raw.Root, &cfg.Root},
		{"ignore", raw.Ignore, &cfg.Ignore},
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
	root, err := resolveRoot(cfg.Root, filepath.Dir(path))
	if err != nil {
		return Config{}, fmt.Errorf("config %s: root: %w", path, err)
	}
	cfg.Root = root
	return cfg, nil
}

// resolveRoot makes a config root absolute: "~/" is the home directory and a
// relative path is relative to the config file's folder.
func resolveRoot(root, configDir string) (string, error) {
	switch {
	case root == "":
		return "", nil
	case root == "~" || strings.HasPrefix(root, "~/"):
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		return filepath.Join(home, strings.TrimPrefix(root, "~")), nil
	case filepath.IsAbs(root):
		return filepath.Clean(root), nil
	default:
		return filepath.Abs(filepath.Join(configDir, root))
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
