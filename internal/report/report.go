// Package report holds the discover report model and renders it as YAML or
// JSON. Map keys are sorted by both encoders, so the output is stable.
package report

import (
	"encoding/json"
	"fmt"
	"io"
	"slices"

	"go.yaml.in/yaml/v3"
)

// formats lists the output formats Write accepts.
var formats = []string{"yaml", "json"}

// Report is the result of discover.
type Report struct {
	DiscoveredAt string             `yaml:"discovered_at" json:"discovered_at"`
	Root         string             `yaml:"root" json:"root"`
	Skipped      []Skipped          `yaml:"skipped" json:"skipped"`
	ByProject    map[string]Project `yaml:"by_project" json:"by_project"`
}

// Skipped is a folder under the root with no project in it.
type Skipped struct {
	Path   string `yaml:"path" json:"path"`
	Reason string `yaml:"reason" json:"reason"`
}

// Project is one project's entry. Empty git facts render as "".
type Project struct {
	Path   string `yaml:"path" json:"path"`
	GitHub string `yaml:"github" json:"github"`
	Branch string `yaml:"branch" json:"branch"`
	Head   string `yaml:"head" json:"head"`
	// Status is known, new, created or waiting.
	Status string `yaml:"status" json:"status"`
	// Components are keyed by folder relative to the project, "." for the
	// root.
	Components map[string]Component `yaml:"components" json:"components"`
	Strands    map[string]*Strand   `yaml:"strands" json:"strands"`
}

// Component is a folder of a project with its own manifest, or one the
// project's .fripouille.yml declares (then Exists may be false).
type Component struct {
	Exists       bool     `yaml:"exists" json:"exists"`
	Languages    []string `yaml:"languages" json:"languages"`
	Tools        []string `yaml:"tools" json:"tools"`
	Tags         []string `yaml:"tags" json:"tags"`
	TagsDetected []string `yaml:"tags_detected" json:"tags_detected"`
	// TagsDeclared is nil when the component declares none, and the detected
	// ones count.
	TagsDeclared Declared `yaml:"tags_declared" json:"tags_declared"`
	Evidence     []string `yaml:"evidence" json:"evidence"`
}

// Declared is a list that is null in a report when it is nil, in YAML too.
type Declared []string

// MarshalYAML implements yaml.Marshaler.
func (d Declared) MarshalYAML() (any, error) {
	if d == nil {
		return nil, nil //nolint:nilnil // what YAML writes as null
	}
	return []string(d), nil
}

// Languages are those of all comps, sorted.
func Languages(comps map[string]Component) []string {
	var out []string
	for _, c := range comps {
		out = append(out, c.Languages...)
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// Tags are those of all comps, sorted.
func Tags(comps map[string]Component) []string {
	var out []string
	for _, c := range comps {
		out = append(out, c.Tags...)
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// Strand is one strand's data for a project. Strand changes fill it in.
type Strand struct{}

// ValidateFormat returns an error naming the allowed formats when format
// is not one of them.
func ValidateFormat(format string) error {
	for _, f := range formats {
		if f == format {
			return nil
		}
	}
	return fmt.Errorf("unknown format %q: use yaml or json", format)
}

// Write renders rep to w in format ("yaml" or "json").
func Write(w io.Writer, rep Report, format string) error {
	if err := ValidateFormat(format); err != nil {
		return err
	}
	return Encode(w, normalise(rep), format)
}

// Encode renders v to w as indented YAML or JSON. Callers check format
// with ValidateFormat first; anything but "json" is YAML.
func Encode(w io.Writer, v any, format string) error {
	if format == "json" {
		enc := json.NewEncoder(w)
		enc.SetIndent("", "  ")
		if err := enc.Encode(v); err != nil {
			return fmt.Errorf("write report: %w", err)
		}
		return nil
	}
	enc := yaml.NewEncoder(w)
	enc.SetIndent(2)
	if err := enc.Encode(v); err != nil {
		return fmt.Errorf("write report: %w", err)
	}
	if err := enc.Close(); err != nil {
		return fmt.Errorf("write report: %w", err)
	}
	return nil
}

// normalise replaces nil lists and maps with empty ones, so they render as
// [] and {} rather than null.
func normalise(rep Report) Report {
	if rep.Skipped == nil {
		rep.Skipped = []Skipped{}
	}
	projects := make(map[string]Project, len(rep.ByProject))
	for name, p := range rep.ByProject {
		if p.Strands == nil {
			p.Strands = map[string]*Strand{}
		}
		comps := make(map[string]Component, len(p.Components))
		for path, c := range p.Components {
			c.Languages = orEmpty(c.Languages)
			c.Tools = orEmpty(c.Tools)
			c.Evidence = orEmpty(c.Evidence)
			comps[path] = c
		}
		p.Components = comps
		projects[name] = p
	}
	rep.ByProject = projects
	return rep
}

func orEmpty(list []string) []string {
	if list == nil {
		return []string{}
	}
	return list
}
