package strand_test

import (
	"maps"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/gotofritz/fripouille/internal/strand"
)

func docs(t *testing.T) strand.Strand {
	t.Helper()
	for _, s := range strand.All() {
		if s.Name() == "docs" {
			return s
		}
	}
	t.Fatal("no strand docs")
	return nil
}

func reader(files map[string]string) func(string) string {
	return func(f string) string { return files[f] }
}

func TestDocs_includes(t *testing.T) {
	for file, want := range map[string]bool{
		"README.md": true, "CONTRIBUTING.md": true, "CHANGELOG.md": true, "docs/user-guide.md": true, "docs/developer-guide.md": true,
		"LICENSE": true, "LICENSE.md": true, "licence.txt": true, "COPYING": true, "UNLICENSE": true, "LICENCE": true,
		"infra/README.md": false, "server/CHANGELOG.md": false, "docs/glossary.md": false, "license_test.go": false, "LICENSES/MIT": false,
	} {
		if got := docs(t).Includes(file); got != want {
			t.Errorf("Includes(%s) = %v, want %v", file, got, want)
		}
	}
}

func TestDocs_units(t *testing.T) {
	s := docs(t)
	uz := s.(strand.Unitizer)
	if got := uz.UnitNames(nil); !reflect.DeepEqual(got, []string{"contributing", "license"}) {
		t.Errorf("names = %v", got)
	}
	units := uz.Units([]string{"CONTRIBUTING.md", "LICENSE", "README.md"}, nil)
	if len(units) != 2 || units[0].Main != "CONTRIBUTING.md" || units[1].Main != "LICENSE" || !reflect.DeepEqual(units[1].Files, []string{"LICENSE"}) {
		t.Errorf("units = %+v", units)
	}
	if got := uz.Units([]string{"LICENSE.md"}, nil); len(got) != 0 {
		t.Errorf("LICENSE.md is the unit %+v", got)
	}
	if got := uz.NotUnit("readme", nil); !strings.Contains(got, "contributing and license") {
		t.Errorf("NotUnit = %q", got)
	}
	if !strand.RepositoryWide(s) || !strand.KeepsOwn(s, "license") || strand.KeepsOwn(s, "contributing") {
		t.Error("the units belong to the repository, and only a licence is kept")
	}
}

func TestDocs_expected(t *testing.T) {
	uz := docs(t).(strand.Unitizer)
	for _, tt := range []struct {
		files, want []string
	}{
		{nil, []string{"contributing", "license"}},
		{[]string{"LICENSE.md"}, []string{"contributing"}},
		{[]string{"Copying.txt"}, []string{"contributing"}},
		{[]string{"themes/x/LICENSE"}, []string{"contributing", "license"}},
	} {
		if got := uz.Expected(strand.Place{Files: tt.files}); !reflect.DeepEqual(got, tt.want) {
			t.Errorf("%v: expected = %v, want %v", tt.files, got, tt.want)
		}
	}
}

const allLinks = "[a](CONTRIBUTING.md) [b](docs/user-guide.md) [c](./docs/developer-guide.md#x) [d](LICENSE)\n"

func TestDocs_documents(t *testing.T) {
	guides := map[string]string{"docs/user-guide.md": "x", "docs/developer-guide.md": "x", "CONTRIBUTING.md": "x", "LICENSE": "x", "docs/shot.png": "x", "server/CHANGELOG.md": "x"}
	for name, tt := range map[string]struct {
		readme    string
		without   []string // files that are not there
		languages []string
		notNeeded []string
		missing   []string
		unlinked  []string
	}{
		"all there":        {readme: allLinks + "![x](docs/shot.png)\n[log](server/CHANGELOG.md)\n"},
		"releases page":    {readme: allLinks + "<img src=\"./docs/shot.png\" width=\"9\">\n[log](../../releases)\n"},
		"HTML and images":  {readme: allLinks + "[![x](docs/shot.png \"title\")](x) <a href='https://github.com/me/x/releases/'>log</a>\n"},
		"absolute link":    {readme: strings.Replace(allLinks, "docs/user", "https://github.com/me/x/blob/main/docs/user", 1) + "![x](/docs/shot.png)\n[log]: CHANGELOG.md\n"},
		"badges only":      {readme: allLinks + "![x](https://img.shields.io/x.png)\n[log](../../releases)\n", missing: []string{"screenshot"}},
		"image not there":  {readme: allLinks + "![x](docs/other.png)\n[log](../../releases)\n", missing: []string{"screenshot"}},
		"in a comment":     {readme: allLinks + "<!-- ![x](docs/shot.png)\n[log](../../releases) -->\n", missing: []string{"changelog", "screenshot"}},
		"one link missing": {readme: strings.Replace(allLinks, "./docs/developer-guide.md", "x", 1), notNeeded: []string{"docs/changelog", "docs/screenshot"}, unlinked: []string{"docs/developer-guide.md"}},
		"guide not there": {
			readme: "[a](CONTRIBUTING.md) [d](LICENSE) [c](docs/developer-guide.md)", without: []string{"docs/user-guide.md"},
			notNeeded: []string{"docs/changelog", "docs/screenshot"}, missing: []string{"user-guide"},
		},
		"guide not needed": {
			readme: "[a](CONTRIBUTING.md) [d](LICENSE) [c](docs/developer-guide.md)", without: []string{"docs/user-guide.md"},
			notNeeded: []string{"docs/changelog", "docs/screenshot", "docs/user-guide"},
		},
		"no README":      {without: []string{"docs/user-guide.md"}, missing: []string{"readme", "user-guide"}},
		"Terraform only": {languages: []string{"terraform"}, without: []string{"docs/user-guide.md", "docs/developer-guide.md"}, missing: []string{"readme"}},
		"no code":        {languages: []string{}, readme: "[a](CONTRIBUTING.md)", without: []string{"docs/user-guide.md", "docs/developer-guide.md", "CONTRIBUTING.md"}, unlinked: []string{"LICENSE"}},
	} {
		t.Run(name, func(t *testing.T) {
			files := maps.Clone(guides)
			if tt.readme != "" {
				files["README.md"] = tt.readme
			}
			for _, f := range tt.without {
				delete(files, f)
			}
			if tt.languages == nil {
				tt.languages = []string{"go", "terraform"}
			}
			p := strand.Place{Languages: tt.languages, Files: slices.Sorted(maps.Keys(files)), NotNeeded: tt.notNeeded}
			got := docs(t).(strand.Documenter).Documents(p, reader(files))
			if !slices.Equal(got.Missing, tt.missing) || !slices.Equal(got.Unlinked, tt.unlinked) || len(got.Unwritten) != 0 {
				t.Errorf("got %+v, want missing %v and unlinked %v", got, tt.missing, tt.unlinked)
			}
			if (got.Links != "") != (len(tt.unlinked) > 0 || slices.Contains(tt.missing, "changelog")) {
				t.Errorf("links = %q", got.Links)
			}
		})
	}
}

func TestDocs_firstDocuments(t *testing.T) {
	d := docs(t).(strand.Documenter)
	p := strand.Place{Languages: []string{"go"}, Files: []string{"CONTRIBUTING.md", "LICENSE.md", "go.mod"}}
	first := d.FirstDocuments("api", p)
	if got := slices.Sorted(maps.Keys(first)); !reflect.DeepEqual(got, []string{"README.md", "docs/developer-guide.md", "docs/user-guide.md"}) {
		t.Fatalf("files = %v", got)
	}
	for _, want := range []string{"# api\n", "(CONTRIBUTING.md)", "(LICENSE.md)", "(docs/user-guide.md)", "(docs/developer-guide.md)", "(../../releases)", "![", "paragraph"} {
		if !strings.Contains(first["README.md"], want) {
			t.Errorf("README.md has no %q:\n%s", want, first["README.md"])
		}
	}
	p.NotNeeded = []string{"docs/readme", "docs/screenshot"}
	if got := d.Documents(strand.Place{Languages: p.Languages, Files: []string{"README.md"}, NotNeeded: p.NotNeeded}, reader(nil)).NeedLess; !slices.Equal(got, []string{"readme"}) {
		t.Errorf("there although not needed: %v", got)
	}
	p.NotNeeded = nil
	p.Files = append(p.Files, "README.md", "docs/developer-guide.md", "docs/user-guide.md")
	got := d.Documents(p, reader(first))
	if !slices.Equal(got.Missing, []string{"screenshot"}) || len(got.Unlinked) != 0 || !slices.Equal(got.Unwritten, []string{"README.md", "docs/developer-guide.md", "docs/user-guide.md"}) {
		t.Errorf("the first versions leave %+v", got)
	}

	bare := d.FirstDocuments("notes", strand.Place{Files: []string{"CHANGELOG.md"}})
	if len(bare) != 1 || strings.Contains(bare["README.md"], "guide") || strings.Contains(bare["README.md"], "![") {
		t.Errorf("without code: %v", bare)
	}
	p = strand.Place{Languages: []string{"go"}, Files: []string{"CHANGELOG.md"}, NotNeeded: []string{"docs/user-guide", "docs/screenshot"}}
	first = d.FirstDocuments("api", p)
	if _, there := first["docs/user-guide.md"]; there || !strings.Contains(first["README.md"], "(CHANGELOG.md)") || strings.Contains(first["README.md"], "![") {
		t.Errorf("with a changelog, and without a user guide or screenshot: %v", first)
	}
}

func TestDocs_requiredKeys(t *testing.T) {
	for _, name := range []string{"readme", "user-guide", "developer-guide", "screenshot", "changelog"} {
		if !strand.IsRequiredKey("docs/" + name) {
			t.Errorf("docs/%s is not known", name)
		}
	}
	if strand.IsRequiredKey("docs/glossary") || !strand.IsUnitKey("docs/license", nil) {
		t.Error("docs/glossary is known, or docs/license is not")
	}
}

// A guide may explain the line that says a document is still to be written.
func TestDocs_documentThatQuotesTheUnwrittenLine(t *testing.T) {
	d := docs(t).(strand.Documenter)
	files := []string{"README.md", "docs/user-guide.md"}
	got := d.Documents(strand.Place{Files: files}, func(string) string {
		return "# Guide\n\nDelete the line\n`<!-- frip: still to be written. Delete this line once it is. -->` once you have.\n"
	})
	if len(got.Unwritten) != 0 {
		t.Errorf("unwritten = %q, want none", got.Unwritten)
	}
}
