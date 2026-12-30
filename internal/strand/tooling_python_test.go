package strand_test

import (
	"maps"
	"slices"
	"strings"
	"testing"
)

func TestTooling_startersForTestsAndTypes(t *testing.T) {
	const pytest, coverage, ty = "pytest.toml", ".coveragerc.toml", "ty.toml"
	for name, tt := range map[string]struct {
		files map[string]string
		want  []string
	}{
		"new project":            {map[string]string{"pyproject.toml": "[project]\nname = \"x\"\n"}, []string{pytest, coverage, ty}},
		"no pyproject":           {nil, []string{pytest, coverage, ty}},
		"two in pyproject":       {map[string]string{"pyproject.toml": "[tool.pytest.ini_options]\naddopts = \"-q\"\n\n[tool.coverage.run]\nbranch = true\n"}, []string{ty}},
		"new form of the table":  {map[string]string{"pyproject.toml": "[tool.pytest]\nstrict = true\n"}, []string{coverage, ty}},
		"indented and commented": {map[string]string{"pyproject.toml": "  [tool.ty.src] # ours\r\ninclude = []\r\n"}, []string{pytest, coverage}},
		"another tool's table":   {map[string]string{"pyproject.toml": "[tool.typos]\n[tool.pytester]\n# [tool.ty]\n"}, []string{pytest, coverage, ty}},
		"pytest.toml":            {map[string]string{pytest: "[pytest]\n"}, []string{coverage, ty}},
		".pytest.toml":           {map[string]string{".pytest.toml": "[pytest]\n"}, []string{coverage, ty}},
		"pytest.ini":             {map[string]string{"pytest.ini": "[pytest]\n"}, []string{coverage, ty}},
		".pytest.ini":            {map[string]string{".pytest.ini": "[pytest]\n"}, []string{coverage, ty}},
		"pytest in tox.ini":      {map[string]string{"tox.ini": "[tox]\n[pytest]\n"}, []string{coverage, ty}},
		"pytest in setup.cfg":    {map[string]string{"setup.cfg": "[metadata]\n[tool:pytest]\n"}, []string{coverage, ty}},
		".coveragerc":            {map[string]string{".coveragerc": "[run]\n"}, []string{pytest, ty}},
		".coveragerc.toml":       {map[string]string{coverage: "[run]\n"}, []string{pytest, ty}},
		"coverage in tox.ini":    {map[string]string{"tox.ini": "[coverage:run]\n"}, []string{pytest, ty}},
		"coverage in setup.cfg":  {map[string]string{"setup.cfg": "[coverage:report]\n"}, []string{pytest, ty}},
		"other tox and setup":    {map[string]string{"tox.ini": "[tox]\n", "setup.cfg": "[metadata]\n"}, []string{pytest, coverage, ty}},
		"ty.toml":                {map[string]string{ty: "[src]\n"}, []string{pytest, coverage}},
		"ruff's own file exists": {map[string]string{".ruff.toml": "line-length = 90\n"}, []string{pytest, coverage, ty}},
	} {
		t.Run(name, func(t *testing.T) {
			read := func(f string) string { return tt.files[f] }
			starters := toolingWirer(t).Starters([]string{"ruff"}, read)
			delete(starters, ".ruff.toml")
			want := slices.Sorted(slices.Values(tt.want))
			if got := slices.Sorted(maps.Keys(starters)); !slices.Equal(got, want) {
				t.Errorf("Starters() = %v, want %v", got, want)
			}
		})
	}
	if got := toolingWirer(t).Starters([]string{"golangci-lint", "eslint"}, func(string) string { return "" }); got[ty] != "" {
		t.Errorf("without ruff: %v", got)
	}
	starters := toolingWirer(t).Starters([]string{"ruff"}, func(string) string { return "" })
	for file, line := range map[string]string{pytest: "strict = true", coverage: "branch = true", ty: `include = ["src", "tests"]`} {
		if !strings.Contains(starters[file], line) {
			t.Errorf("%s = %q, want %s", file, starters[file], line)
		}
	}
}
