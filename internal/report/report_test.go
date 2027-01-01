package report_test

import (
	"bytes"
	"encoding/json"
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gotofritz/fripouille/internal/report"
)

var update = flag.Bool("update", false, "rewrite golden files")

func sample() report.Report {
	return report.Report{
		DiscoveredAt: "2026-12-23T10:00:00Z",
		Root:         "/home/me/work",
		Skipped:      []report.Skipped{{Path: "notes", Reason: `no "main" folder within 2 levels`}},
		ByProject: map[string]report.Project{
			"fripouille": {Path: "/home/me/work/fripouille/main", GitHub: "gotofritz/fripouille", Branch: "main", Head: "a939817", Status: "known",
				Components: map[string]report.Component{
					".": {Exists: true, Languages: []string{"go"}, Tools: []string{"make"}, Tags: []string{"cli"}, TagsDetected: []string{"cli"},
						Evidence: []string{"Makefile", "cmd/frip/main.go", "go.mod"}},
					"server": {Tags: []string{"fastapi", "htmx"}, TagsDetected: []string{}, TagsDeclared: []string{"fastapi", "htmx"}},
					"ui":     {Exists: true, Tags: []string{}, TagsDetected: []string{"cli"}, TagsDeclared: []string{}},
				}},
			"clientA/p2": {Path: "/home/me/work/clientA/p2/main", Status: "new"},
		},
	}
}

func TestWrite_golden(t *testing.T) {
	for _, format := range []string{"yaml", "json"} {
		t.Run(format, func(t *testing.T) {
			var buf bytes.Buffer
			if err := report.Write(&buf, sample(), format); err != nil {
				t.Fatalf("Write() error = %v", err)
			}
			golden := filepath.Join("testdata", "sample."+format)
			if *update {
				if err := os.WriteFile(golden, buf.Bytes(), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			want, err := os.ReadFile(golden)
			if err != nil {
				t.Fatal(err)
			}
			if got := buf.String(); got != string(want) {
				t.Errorf("Write(%s) =\n%s\nwant\n%s", format, got, want)
			}
		})
	}
}

func TestWrite_jsonIsValid(t *testing.T) {
	var buf bytes.Buffer
	if err := report.Write(&buf, sample(), "json"); err != nil {
		t.Fatal(err)
	}
	var doc map[string]any
	if err := json.Unmarshal(buf.Bytes(), &doc); err != nil {
		t.Fatalf("output is not valid JSON: %v", err)
	}
	if _, ok := doc["by_project"]; !ok {
		t.Error("JSON has no by_project")
	}
}

func TestWrite_emptyListsAndMaps(t *testing.T) {
	var buf bytes.Buffer
	if err := report.Write(&buf, report.Report{Root: "/r"}, "yaml"); err != nil {
		t.Fatal(err)
	}
	rep := report.Report{Root: "/r", ByProject: map[string]report.Project{"p": {Components: map[string]report.Component{"x": {}}}}}
	buf.Reset()
	if err := report.Write(&buf, rep, "yaml"); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"skipped: []", "languages: []", "tools: []", "evidence: []", "strands: {}"} {
		if !strings.Contains(buf.String(), want) {
			t.Errorf("output lacks %q:\n%s", want, buf.String())
		}
	}
}

func TestValidateFormat(t *testing.T) {
	for _, f := range []string{"yaml", "json"} {
		if err := report.ValidateFormat(f); err != nil {
			t.Errorf("ValidateFormat(%q) = %v", f, err)
		}
	}
	err := report.ValidateFormat("xml")
	if err == nil || !strings.Contains(err.Error(), "yaml") || !strings.Contains(err.Error(), "json") {
		t.Errorf("ValidateFormat(xml) = %v, want an error naming yaml and json", err)
	}
	if err := report.Write(&bytes.Buffer{}, sample(), "xml"); err == nil {
		t.Error("Write(xml) error = nil")
	}
}

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, os.ErrClosed }

func TestWrite_writerError(t *testing.T) {
	for _, f := range []string{"yaml", "json"} {
		if err := report.Write(failingWriter{}, sample(), f); err == nil {
			t.Errorf("Write(%s) to a failing writer: error = nil", f)
		}
	}
}
