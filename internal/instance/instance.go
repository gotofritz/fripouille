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
	// function. Names are not checked here.
	Components map[string]string
}

type rawFile struct {
	Components map[string]rawComponent `yaml:"components"`
}

type rawComponent struct {
	Function string `yaml:"function"`
}

// Load reads dir's instance file. Problems never fail: each one becomes a
// warning, and what could not be read is left out.
func Load(dir string) (File, []string) {
	f := File{Components: map[string]string{}}
	data, err := os.ReadFile(filepath.Join(dir, FileName))
	if errors.Is(err, fs.ErrNotExist) {
		return f, nil
	}
	f.Exists = true
	if err != nil {
		return f, []string{fmt.Sprintf("%s: %v", FileName, err)}
	}
	var raw rawFile
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	if err := dec.Decode(&raw); err != nil && !errors.Is(err, io.EOF) {
		return f, []string{fmt.Sprintf("%s: %v", FileName, err)}
	}
	var warnings []string
	for p, c := range raw.Components {
		clean, ok := cleanPath(p)
		if !ok {
			warnings = append(warnings, fmt.Sprintf("%s: components: %q is not a folder inside the repository", FileName, p))
			continue
		}
		f.Components[clean] = c.Function
	}
	return f, warnings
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

// Write creates dir's instance file declaring each component's function,
// with "unknown" where none was detected. It refuses to replace an
// existing file.
func Write(dir string, components map[string]string) error {
	paths := make([]string, 0, len(components))
	for p := range components {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	var b strings.Builder
	b.WriteString("# Created by frip discover. Declare or correct component functions here.\n")
	b.WriteString("# \"unknown\" means not decided yet: detection still applies.\n")
	if len(paths) == 0 {
		b.WriteString("components: {}\n")
	} else {
		b.WriteString("components:\n")
	}
	for _, p := range paths {
		fn := components[p]
		if fn == "" {
			fn = "unknown"
		}
		key, _ := yaml.Marshal(p)  //nolint:errcheck // a string always marshals
		val, _ := yaml.Marshal(fn) //nolint:errcheck // a string always marshals
		fmt.Fprintf(&b, "  %s: { function: %s }\n", strings.TrimSpace(string(key)), strings.TrimSpace(string(val)))
	}
	f, err := os.OpenFile(filepath.Join(dir, FileName), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644) //nolint:gosec // a repository file, meant to be readable
	if err != nil {
		return fmt.Errorf("%s: %w", FileName, err)
	}
	if _, err := f.WriteString(b.String()); err != nil {
		_ = f.Close() //nolint:errcheck // the write error is the one to report
		return fmt.Errorf("%s: %w", FileName, err)
	}
	if err := f.Close(); err != nil {
		return fmt.Errorf("%s: %w", FileName, err)
	}
	return nil
}
