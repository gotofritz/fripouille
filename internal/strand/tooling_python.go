package strand

import (
	"regexp"
	"slices"
)

// pythonStarter is the first version of a file with the settings of a Python
// tool. All that is in it is the repository's own to change.
type pythonStarter struct {
	file, first string
	// others are the other files that hold only this tool's settings.
	others []string
	// tables are lines that start its settings in a file it shares.
	tables map[string]*regexp.Regexp
}

func pythonStarters() []pythonStarter {
	table := func(start string) *regexp.Regexp { return regexp.MustCompile(`^\s*\[` + start) }
	return []pythonStarter{
		{
			file: "pytest.toml", others: []string{".pytest.toml", "pytest.ini", ".pytest.ini"},
			tables: map[string]*regexp.Regexp{pyproject: table(`tool\.pytest[\].]`), "tox.ini": table(`pytest\]`), "setup.cfg": table(`tool:pytest\]`)},
			first:  "# pytest's settings. Read by pytest 9 and later.\n[pytest]\n# Refuses unknown settings and markers, and an xfail that passes.\nstrict = true\ntestpaths = [\"tests\"]\n",
		},
		{
			file: ".coveragerc.toml", others: []string{".coveragerc"},
			tables: map[string]*regexp.Regexp{pyproject: table(`tool\.coverage\.`), "tox.ini": table(`coverage:`), "setup.cfg": table(`coverage:`)},
			first:  "# coverage's settings. Read by coverage 7.13 and later.\n\n[report]\nexclude_also = [\"if TYPE_CHECKING:\"]\n\n[run]\nbranch = true\n",
		},
		{
			file:   "ty.toml",
			tables: map[string]*regexp.Regexp{pyproject: table(`tool\.ty[\].]`)},
			first:  "# ty's settings: what it checks.\n[src]\ninclude = [\"src\", \"tests\"]\n",
		},
	}
}

// thereAlready reports whether the tool has settings, which the new file would
// hide.
func (s pythonStarter) thereAlready(read func(file string) string) bool {
	if slices.ContainsFunc(append([]string{s.file}, s.others...), func(f string) bool { return read(f) != "" }) {
		return true
	}
	for f, table := range s.tables {
		if slices.ContainsFunc(normalise(read(f)), table.MatchString) {
			return true
		}
	}
	return false
}
