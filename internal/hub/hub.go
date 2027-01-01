// Package hub keeps frip's own record on this machine: the repositories it
// knows and the ones the user chose to ignore. Only frip writes it.
package hub

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"go.yaml.in/yaml/v3"
)

// FileName is the hub's file name, at the top of the store.
const FileName = "hub.yml"

// Hub is the content of hub.yml.
type Hub struct {
	// Root is the folder frip looks under, as typed: absolute or "~/".
	Root string `yaml:"root,omitempty"`
	// Instances maps a project name to where it lives.
	Instances map[string]Instance `yaml:"instances"`
	// Ignored lists absolute paths of repositories discover leaves out.
	Ignored []string `yaml:"ignored"`
	// Units maps a unit key to its canonical versions.
	Units map[string]Unit `yaml:"units,omitempty"`
}

// Unit is a unit's canonical versions, numbered from 1.
type Unit struct {
	Versions map[int]Version `yaml:"versions"`
}

// Version records where a version came from. Its content is in the store.
type Version struct {
	From        string `yaml:"from"`
	Commit      string `yaml:"commit"`
	Path        string `yaml:"path"`
	Fingerprint string `yaml:"fingerprint"`
}

// Latest is the highest version number, 0 when there is none.
func (u Unit) Latest() int {
	n := 0
	for v := range u.Versions {
		n = max(n, v)
	}
	return n
}

// Instance is a repository frip knows.
type Instance struct {
	Path   string `yaml:"path"`
	GitHub string `yaml:"github"`
	// Pull is the address of the pull request that adds the instance file,
	// while the folder does not have it.
	Pull string `yaml:"pull,omitempty"`
}

// Load reads the hub at path. A missing hub is empty; an invalid one is an
// error naming the file.
func Load(path string) (Hub, error) {
	h := Hub{Instances: map[string]Instance{}}
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return h, nil
	}
	if err != nil {
		return Hub{}, fmt.Errorf("hub %s: %w", path, err)
	}
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	if err := dec.Decode(&h); err != nil && !errors.Is(err, io.EOF) {
		return Hub{}, fmt.Errorf("hub %s: %w", path, err)
	}
	if h.Instances == nil {
		h.Instances = map[string]Instance{}
	}
	if h.Root != "" && !isHomeRelative(h.Root) && !filepath.IsAbs(filepath.FromSlash(h.Root)) {
		return Hub{}, fmt.Errorf("hub %s: root %q must be absolute or start with ~/", path, h.Root)
	}
	return h, nil
}

func isHomeRelative(p string) bool {
	return p == "~" || strings.HasPrefix(p, "~/")
}

// RootDir returns Root as an absolute path, with "~/" read as the home
// folder; "" when Root is unset.
func (h Hub) RootDir() (string, error) {
	if !isHomeRelative(h.Root) {
		if h.Root == "" {
			return "", nil
		}
		return filepath.Clean(filepath.FromSlash(h.Root)), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("hub root %s: %w", h.Root, err)
	}
	return filepath.Join(home, filepath.FromSlash(strings.TrimPrefix(h.Root, "~"))), nil
}

// NameOf is the name of the instance at dir, else dir's own.
func (h Hub) NameOf(dir string) string {
	for name, in := range h.Instances {
		if filepath.Clean(in.Path) == filepath.Clean(dir) {
			return name
		}
	}
	return filepath.Base(dir)
}

// PullOf is the address of the pull request that the instance at dir waits
// for, "" when it waits for none.
func (h Hub) PullOf(dir string) string {
	for _, in := range h.Instances {
		if in.Pull != "" && filepath.Clean(in.Path) == filepath.Clean(dir) {
			return in.Pull
		}
	}
	return ""
}

// Forget removes the instances at dir.
func (h *Hub) Forget(dir string) {
	for name, in := range h.Instances {
		if filepath.Clean(in.Path) == filepath.Clean(dir) {
			delete(h.Instances, name)
		}
	}
}

// Under lists the names of the instances in root, sorted.
func (h Hub) Under(root string) []string {
	var names []string
	for name, in := range h.Instances {
		rel, err := filepath.Rel(root, in.Path)
		if err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	return names
}

// Ignore adds path to the ignored list, once, and removes an instance there.
func (h *Hub) Ignore(path string) {
	h.Forget(path)
	if !h.IsIgnored(path) {
		h.Ignored = append(h.Ignored, path)
	}
}

// Unignore removes entry from the ignored list.
func (h *Hub) Unignore(entry string) {
	kept := h.Ignored[:0]
	for _, p := range h.Ignored {
		if p != entry {
			kept = append(kept, p)
		}
	}
	h.Ignored = kept
}

// IsIgnored reports whether path is on the ignored list.
func (h Hub) IsIgnored(path string) bool {
	for _, p := range h.Ignored {
		if p == path {
			return true
		}
	}
	return false
}

// Save writes h to path atomically: readers see the old file or the new
// one, never a partial file. The folder is created when missing.
func Save(path string, h Hub) error {
	h.Ignored = append([]string{}, h.Ignored...)
	sort.Strings(h.Ignored)
	if h.Instances == nil {
		h.Instances = map[string]Instance{}
	}
	var buf bytes.Buffer
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	// Encoding plain strings and maps cannot fail.
	_ = enc.Encode(h) //nolint:errcheck // see above
	_ = enc.Close()   //nolint:errcheck // see above
	if err := writeAtomic(path, buf.Bytes()); err != nil {
		return fmt.Errorf("hub %s: %w", path, err)
	}
	return nil
}

func writeAtomic(path string, data []byte) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return err
	}
	tmp := filepath.Join(dir, fmt.Sprintf(".%s.%d.tmp", filepath.Base(path), os.Getpid()))
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp) //nolint:errcheck // the rename error is the one to report
		return err
	}
	return nil
}
