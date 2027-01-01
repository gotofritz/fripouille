// Package instance reads a repository's own .fripouille.yml, where the
// repository declares what its components are for.
package instance

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"go.yaml.in/yaml/v3"
)

// FileName is the instance file's name, at the repository root.
const FileName = ".fripouille.yml"

// File is the content of an instance file.
type File struct {
	// Exists reports whether the repository has the file at all.
	Exists bool
	// Components maps a component path ("." for the root) to its declared
	// tags: nil when it declares none, which is not the same as an empty
	// list. Names are not checked here.
	Components map[string][]string
	// Synced maps a component path, then a unit key, to what the
	// repository last received or adopted.
	Synced map[string]map[string]Synced
	// NotNeeded maps a component path to the keys of the units and
	// required targets it does without on purpose. frip adds to it only when the user says so.
	NotNeeded map[string][]string
	// NotRequired are the file names of the workflows that the default branch
	// does not wait for on purpose. frip never writes it.
	NotRequired []string
}

// Synced is one unit's entry under synced.
type Synced struct {
	Version int    `yaml:"version"`
	Path    string `yaml:"path"`
	Mode    string `yaml:"mode,omitempty"`
}

// Modes say how a unit is kept in a repository.
const (
	Managed = "managed"
	Seeded  = "seeded"
	Local   = "local"
)

type rawFile struct {
	Components  map[string]rawComponent      `yaml:"components"`
	Synced      map[string]map[string]Synced `yaml:"synced"`
	NotNeeded   map[string][]string          `yaml:"not_needed"`
	NotRequired []string                     `yaml:"not_required"`
}

type rawComponent struct {
	Tags []string `yaml:"tags"`
	// Function is what files from before tags have (#116 removes it).
	Function string `yaml:"function"`
}

// tags are the declared ones, or those that the old function stands for.
func (c rawComponent) tags() []string {
	if c.Tags != nil {
		return c.Tags
	}
	switch c.Function {
	case "app", "browser-extension", "cli":
		return []string{c.Function}
	case "django-app":
		return []string{"django"}
	case "fastapi-app":
		return []string{"fastapi"}
	}
	return nil
}

// Load reads dir's instance file. Problems never fail: each one becomes a
// warning, and what could not be read is left out.
func Load(dir string) (File, []string) {
	f := File{Components: map[string][]string{}, Synced: map[string]map[string]Synced{}, NotNeeded: map[string][]string{}}
	data, err := os.ReadFile(filepath.Join(dir, FileName))
	if errors.Is(err, fs.ErrNotExist) {
		return f, nil
	}
	if err != nil {
		f.Exists = true
		return f, []string{fmt.Sprintf("%s: %v", FileName, err)}
	}
	return Parse(data)
}

// Parse reads the content of an instance file, as Load does.
func Parse(data []byte) (File, []string) {
	f := File{Exists: true, Components: map[string][]string{}, Synced: map[string]map[string]Synced{}, NotNeeded: map[string][]string{}}
	var raw rawFile
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	if err := dec.Decode(&raw); err != nil && !errors.Is(err, io.EOF) {
		return f, []string{fmt.Sprintf("%s: %v", FileName, err)}
	}
	var warnings []string
	old := false
	for p, c := range raw.Components {
		old = old || c.Function != ""
		clean, ok := cleanPath(p)
		if !ok {
			warnings = append(warnings, fmt.Sprintf("%s: components: %q is not a folder inside the repository", FileName, p))
			continue
		}
		f.Components[clean] = c.tags()
	}
	if old {
		warnings = append(warnings, FileName+": tags replace function: write \"function: cli\" as \"tags: [cli]\", "+
			"django-app as django, fastapi-app as fastapi, and {} for a function that is no tag")
	}
	for comp, units := range raw.Synced {
		clean, ok := cleanPath(comp)
		if !ok {
			warnings = append(warnings, fmt.Sprintf("%s: synced: %q is not a folder inside the repository", FileName, comp))
			continue
		}
		for key, u := range units {
			switch u.Mode {
			case "":
				u.Mode = Managed
			case Managed, Seeded, Local:
			default:
				warnings = append(warnings, fmt.Sprintf("%s: synced: %s: mode %q is not managed, seeded or local", FileName, key, u.Mode))
				continue
			}
			if f.Synced[clean] == nil {
				f.Synced[clean] = map[string]Synced{}
			}
			f.Synced[clean][key] = u
		}
	}
	for comp, keys := range raw.NotNeeded {
		clean, ok := cleanPath(comp)
		if !ok {
			warnings = append(warnings, fmt.Sprintf("%s: not_needed: %q is not a folder inside the repository", FileName, comp))
			continue
		}
		f.NotNeeded[clean] = append(f.NotNeeded[clean], keys...)
	}
	f.NotRequired = raw.NotRequired
	return f, warnings
}

// SetSynced records s for unit key of component comp in dir's instance
// file, keeping the rest of the file and its comments. The file must
// exist. A managed mode is left implicit.
func SetSynced(dir, comp, key string, s Synced) error {
	path := filepath.Join(dir, FileName)
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("%s: %w", FileName, err)
	}
	out, err := WithSynced(data, comp, key, s)
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, out, 0o644); err != nil { //nolint:gosec // a repository file, meant to be readable
		return fmt.Errorf("%s: %w", FileName, err)
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp) //nolint:errcheck // the rename error is the one to report
		return fmt.Errorf("%s: %w", FileName, err)
	}
	return nil
}

// WithSynced returns the instance file content data with s recorded for
// unit key of component comp, keeping the rest and its comments.
func WithSynced(data []byte, comp, key string, s Synced) ([]byte, error) {
	doc, err := parseDocument(data)
	if err != nil {
		return nil, err
	}
	if s.Mode == Managed {
		s.Mode = ""
	}
	var entry yaml.Node
	if err := entry.Encode(s); err != nil {
		return nil, fmt.Errorf("%s: %w", FileName, err)
	}
	entry.Style = yaml.FlowStyle
	synced := child(doc.Content[0], "synced")
	units := child(synced, comp)
	set(units, key, &entry)
	return encode(doc)
}

// WithNotNeeded returns the instance file content data with unit key declared
// as not needed by component comp, keeping the rest and its comments.
func WithNotNeeded(data []byte, comp, key string) ([]byte, error) {
	doc, err := parseDocument(data)
	if err != nil {
		return nil, err
	}
	units := child(doc.Content[0], "not_needed")
	entry := &yaml.Node{Kind: yaml.ScalarNode, Value: key}
	for i := 0; i+1 < len(units.Content); i += 2 {
		if list := units.Content[i+1]; units.Content[i].Value == comp && list.Kind == yaml.SequenceNode {
			if !slices.ContainsFunc(list.Content, func(n *yaml.Node) bool { return n.Value == key }) {
				list.Content = append(list.Content, entry)
			}
			return encode(doc)
		}
	}
	set(units, comp, &yaml.Node{Kind: yaml.SequenceNode, Style: yaml.FlowStyle, Content: []*yaml.Node{entry}})
	return encode(doc)
}

// parseDocument reads data to change it; an empty file becomes a mapping.
func parseDocument(data []byte) (*yaml.Node, error) {
	var doc yaml.Node
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return nil, fmt.Errorf("%s: %w", FileName, err)
	}
	if doc.Kind == 0 {
		doc = yaml.Node{Kind: yaml.DocumentNode, Content: []*yaml.Node{{Kind: yaml.MappingNode}}}
	}
	return &doc, nil
}

func encode(doc *yaml.Node) ([]byte, error) {
	var buf bytes.Buffer
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := errors.Join(enc.Encode(doc), enc.Close()); err != nil {
		return nil, fmt.Errorf("%s: %w", FileName, err)
	}
	return buf.Bytes(), nil
}

// child returns the mapping under key in m, adding an empty block one.
func child(m *yaml.Node, key string) *yaml.Node {
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value == key {
			v := m.Content[i+1]
			if v.Kind != yaml.MappingNode {
				*v = yaml.Node{Kind: yaml.MappingNode}
			}
			v.Style = 0
			return v
		}
	}
	v := &yaml.Node{Kind: yaml.MappingNode}
	m.Content = append(m.Content, &yaml.Node{Kind: yaml.ScalarNode, Value: key}, v)
	return v
}

// set puts value under key in m, replacing an existing one.
func set(m *yaml.Node, key string, value *yaml.Node) {
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value == key {
			m.Content[i+1] = value
			return
		}
	}
	m.Content = append(m.Content, &yaml.Node{Kind: yaml.ScalarNode, Value: key}, value)
}

// cleanPath turns a declared path into the form components use: slash
// separated, relative, "." for the root. It rejects paths leaving dir.
func cleanPath(p string) (string, bool) {
	p = strings.ReplaceAll(p, `\`, "/")
	if path.IsAbs(p) || filepath.IsAbs(p) {
		return "", false
	}
	clean := path.Clean(p)
	if clean == ".." || strings.HasPrefix(clean, "../") {
		return "", false
	}
	return clean, true
}

// New is the content of a new instance file declaring each component's tags,
// and nothing for a component without any.
func New(components map[string][]string) []byte {
	paths := make([]string, 0, len(components))
	for p := range components {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	var b strings.Builder
	b.WriteString("# Created by frip discover. Declare or correct the tags of each component here.\n")
	b.WriteString("# {} declares nothing: frip goes by the files.\n")
	if len(paths) == 0 {
		b.WriteString("components: {}\n")
	} else {
		b.WriteString("components:\n")
	}
	for _, p := range paths {
		key, _ := yaml.Marshal(p) //nolint:errcheck // a string always marshals
		val := "{}"
		if tags := components[p]; len(tags) > 0 {
			val = "{ tags: [" + strings.Join(tags, ", ") + "] }" // frip's own names, which need no quotes
		}
		fmt.Fprintf(&b, "  %s: %s\n", strings.TrimSpace(string(key)), val)
	}
	return []byte(b.String())
}

// Write creates dir's instance file with the content of New. It refuses to
// replace an existing file.
func Write(dir string, components map[string][]string) error {
	f, err := os.OpenFile(filepath.Join(dir, FileName), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644) //nolint:gosec // a repository file, meant to be readable
	if err != nil {
		return fmt.Errorf("%s: %w", FileName, err)
	}
	if _, err := f.Write(New(components)); err != nil {
		_ = f.Close() //nolint:errcheck // the write error is the one to report
		return fmt.Errorf("%s: %w", FileName, err)
	}
	if err := f.Close(); err != nil {
		return fmt.Errorf("%s: %w", FileName, err)
	}
	return nil
}

// Find walks up from dir to the folder holding an instance file.
func Find(dir string) (string, bool) {
	for d := filepath.Clean(dir); ; {
		if _, err := os.Stat(filepath.Join(d, FileName)); err == nil {
			return d, true
		}
		parent := filepath.Dir(d)
		if parent == d {
			return "", false
		}
		d = parent
	}
}
