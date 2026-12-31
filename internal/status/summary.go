package status

import (
	"fmt"
	"sort"
	"strings"
)

// Summary is the short status report: what each instance holds and what
// needs attention, without files, dates or fingerprints.
type Summary struct {
	Root       string                   `yaml:"root" json:"root"`
	StatusAt   string                   `yaml:"status_at" json:"status_at"`
	Strands    []string                 `yaml:"strands" json:"strands"`
	ByInstance map[string]SummaryEntry  `yaml:"by_instance" json:"by_instance"`
	New        map[string]string        `yaml:"new" json:"new"`
	Missing    map[string]string        `yaml:"missing" json:"missing"`
	ByStrand   map[string]SummaryStrand `yaml:"by_strand" json:"by_strand"`
}

// SummaryEntry is one instance in the summary.
type SummaryEntry struct {
	Path       string                      `yaml:"path" json:"path"`
	GitHub     string                      `yaml:"github" json:"github"`
	Components map[string]SummaryComponent `yaml:"components" json:"components"`
	Issues     []string                    `yaml:"issues,omitempty" json:"issues,omitempty"`
}

// SummaryComponent is a component's languages, function and the strands
// it has files in.
type SummaryComponent struct {
	Languages []string `yaml:"languages,flow" json:"languages"`
	Function  string   `yaml:"function" json:"function"`
	Strands   []string `yaml:"strands,flow" json:"strands"`
}

// SummaryStrand lists each file path and target with the
// "instance/component" names it is in.
type SummaryStrand struct {
	Files   map[string][]string `yaml:"files" json:"files"`
	Targets map[string][]string `yaml:"targets,omitempty" json:"targets,omitempty"`
}

// Summarize derives the summary from the full report.
func Summarize(rep Report) Summary {
	s := Summary{
		Root: rep.Root, StatusAt: rep.StatusAt, Strands: rep.Strands,
		ByInstance: map[string]SummaryEntry{}, New: rep.New, Missing: rep.Missing,
		ByStrand: map[string]SummaryStrand{},
	}
	for name, in := range rep.ByInstance {
		e := SummaryEntry{Path: in.Path, GitHub: in.GitHub, Components: map[string]SummaryComponent{}}
		for comp, info := range in.Components {
			e.Components[comp] = SummaryComponent{Languages: info.Languages, Function: info.Function, Strands: []string{}}
		}
		if issue := in.Copy.issue(); issue != "" {
			e.Issues = append(e.Issues, issue)
		}
		for _, sn := range sortedKeys(in.Strands) {
			is := in.Strands[sn]
			if is == nil {
				continue
			}
			for comp := range is.Components {
				c, ok := e.Components[comp]
				if !ok {
					c = SummaryComponent{Languages: []string{}, Function: noComponent.Function}
				}
				c.Strands = append(c.Strands, sn)
				e.Components[comp] = c
			}
			e.Issues = append(e.Issues, issues(sn, is)...)
		}
		s.ByInstance[name] = e
	}
	for sn, sr := range rep.ByStrand {
		out := SummaryStrand{Files: map[string][]string{}}
		for _, g := range sr.Groups {
			merge(out.Files, g.Files)
			if len(g.Targets) > 0 {
				if out.Targets == nil {
					out.Targets = map[string][]string{}
				}
				merge(out.Targets, g.Targets)
			}
		}
		s.ByStrand[sn] = out
	}
	return s
}

func merge(into map[string][]string, from map[string][]Variant) {
	for p, variants := range from {
		for _, v := range variants {
			into[p] = append(into[p], v.In...)
		}
		sort.Strings(into[p])
	}
}

// issues lists a strand's problems in an instance, by component.
func issues(strandName string, is *InstanceStrand) []string {
	comps := map[string]bool{}
	for c := range is.Components {
		comps[c] = true
	}
	for c := range is.MissingUnits {
		comps[c] = true
	}
	var out []string
	for _, comp := range sortedKeys(comps) {
		prefix := strandName + " " + comp + ": "
		if missing := is.MissingUnits[comp]; len(missing) > 0 {
			out = append(out, prefix+"missing "+plural("unit", len(missing))+" "+strings.Join(missing, ", "))
		}
		c := is.Components[comp]
		for _, name := range sortedKeys(c.Units) {
			v := c.Units[name].Version
			switch {
			case v.State == StateBehind && v.Latest == 0:
				out = append(out, fmt.Sprintf("%sunit %s is behind: frip update writes it again", prefix, name))
			case v.State == StateBehind:
				out = append(out, fmt.Sprintf("%sunit %s is behind (synced %d, latest %d)", prefix, name, v.Synced, v.Latest))
			case v.State == StateModified:
				out = append(out, fmt.Sprintf("%sunit %s is modified (synced %d, latest %d)", prefix, name, v.Synced, v.Latest))
			case v.State == StateUnsynced:
				out = append(out, fmt.Sprintf("%sunit %s is unsynced (latest %d)", prefix, name, v.Latest))
			}
			setup := c.Units[name].Setup
			for _, issue := range []string{setupIssue(name, setup), waitIssue(setup)} {
				if issue != "" {
					out = append(out, prefix+issue)
				}
			}
		}
		if len(c.Missing) > 0 {
			out = append(out, prefix+"missing "+plural("target", len(c.Missing))+" "+strings.Join(c.Missing, ", "))
		}
	}
	if n := len(is.MissingDocuments); n > 0 {
		out = append(out, strandName+" .: missing "+plural("document", n)+" "+strings.Join(is.MissingDocuments, ", "))
	}
	for _, file := range is.Unwritten {
		out = append(out, fmt.Sprintf("%s .: %s is still to be written", strandName, file))
	}
	for _, file := range sortedKeys(is.Broken) {
		out = append(out, fmt.Sprintf("%s .: %s: %s", strandName, file, is.Broken[file]))
	}
	for _, file := range sortedKeys(is.Lacks) {
		comp := "."
		for c := range is.Components {
			if strings.HasPrefix(file, c+"/") && (comp == "." || len(c) > len(comp)) {
				comp = c
			}
		}
		out = append(out, fmt.Sprintf("%s %s: %s lacks %s", strandName, comp, file, strings.Join(is.Lacks[file], ", ")))
	}
	return out
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
