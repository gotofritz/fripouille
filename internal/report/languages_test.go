package report_test

import (
	"reflect"
	"testing"

	"github.com/gotofritz/fripouille/internal/report"
)

func TestLanguages(t *testing.T) {
	comps := map[string]report.Component{
		"infra": {}, "server": {Languages: []string{"python"}}, "tools": {Languages: []string{"go", "python"}},
	}
	if got, want := report.Languages(comps), []string{"go", "python"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Languages() = %v, want %v", got, want)
	}
	if got := report.Languages(nil); len(got) != 0 {
		t.Errorf("without components: %v", got)
	}
}
