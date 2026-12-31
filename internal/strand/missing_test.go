package strand_test

import (
	"reflect"
	"testing"

	"github.com/gotofritz/fripouille/internal/strand"
)

func TestMissing(t *testing.T) {
	languages := []string{"go", "python", "typescript"}
	everything := func(string) bool { return true }
	for _, tc := range []struct {
		name      string
		strand    string
		places    map[string]strand.Place
		versioned func(string) bool
		want      map[string][]string
	}{
		{
			"what a component's languages and Makefile call for", "make",
			map[string]strand.Place{".": {Languages: []string{"go"}, Files: []string{"Makefile"}}, "ui": {Languages: []string{"typescript"}}},
			everything,
			map[string][]string{".": {"common", "go"}, "ui": {"typescript"}},
		},
		{
			"not what it, or a folder above it, has", "make",
			map[string]strand.Place{".": {Files: []string{"Makefile", "mk/common.mk"}}, "a/b": {Languages: []string{"go"}, Files: []string{"Makefile", "mk/go.mk"}}},
			everything,
			map[string][]string{},
		},
		{
			"not what it does without", "make",
			map[string]strand.Place{".": {Languages: []string{"go", "python"}, NotNeeded: []string{"make/go"}}},
			everything,
			map[string][]string{".": {"python"}},
		},
		{
			"only what has a version", "make",
			map[string]strand.Place{".": {Languages: []string{"go", "python"}}},
			func(key string) bool { return key == "make/python" },
			map[string][]string{".": {"python"}},
		},
		{
			"a unit of the whole repository", "github",
			map[string]strand.Place{".": {}},
			everything,
			map[string][]string{".": {"pr-template", "pr-title", "settings"}},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := strand.Missing(byName(t, tc.strand), tc.places, languages, tc.versioned); !reflect.DeepEqual(got, tc.want) {
				t.Errorf("Missing() = %v, want %v", got, tc.want)
			}
		})
	}
}

func byName(t *testing.T, name string) strand.Strand {
	t.Helper()
	for _, s := range strand.All() {
		if s.Name() == name {
			return s
		}
	}
	t.Fatalf("no strand %s", name)
	return nil
}
