package ghx_test

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/gotofritz/fripouille/internal/ghx"
)

func TestRunner_Repository(t *testing.T) {
	r := fake(t, `{"full_name":"me/new-name","private":false,"description":null,"homepage":"https://x.org","topics":["a"],"is_template":true,`+
		`"has_issues":true,"has_projects":false,"has_wiki":true,"has_discussions":false,"default_branch":"main","permissions":{"admin":true}}`)
	got, err := r.Repository(context.Background(), "me/api")
	want := ghx.Repository{FullName: "me/new-name", Public: true, Admin: true, Homepage: "https://x.org", Topics: []string{"a"}, IsTemplate: true, HasIssues: true, HasWiki: true, DefaultBranch: "main"}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("Repository() = %+v, %v; want %+v", got, err, want)
	}
	if got, err := fake(t, `{"private":true}`).Repository(context.Background(), "me/api"); err != nil || got.Public || got.Admin {
		t.Errorf("a private one = %+v, %v", got, err)
	}
	if _, err := fake(t, "refused").Repository(context.Background(), "me/api"); err == nil {
		t.Error("no error when GitHub refuses")
	}
}

func TestRunner_VariableValues(t *testing.T) {
	got, err := fake(t, `{"variables":[{"name":"A","value":"1"}]}{"variables":[{"name":"B","value":"2"}]}`).VariableValues(context.Background(), "me/api")
	if want := map[string]string{"A": "1", "B": "2"}; err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("VariableValues() = %v, %v; want %v", got, err, want)
	}
}

func TestRunner_BranchRulesets(t *testing.T) {
	r := fake(t, "rulesets")
	got, err := r.BranchRulesets(context.Background(), "me/api")
	want := []ghx.Ruleset{{ID: 7, Name: "main", Include: []string{"~DEFAULT_BRANCH"}, Exclude: []string{"refs/heads/x"}, Checks: []string{"qa", "title"}}}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("BranchRulesets() = %+v, %v; want %+v", got, err, want)
	}
}

const secret = "s3cret-value"

func TestWriter(t *testing.T) {
	for _, tc := range []struct {
		name  string
		do    func(*ghx.Writer) error
		args  string
		stdin string
	}{
		{"variable", func(w *ghx.Writer) error { return w.SetVariable(context.Background(), "me/api", "TF_WORKSPACE", "api") },
			"variable set TF_WORKSPACE --repo github.com/me/api --body=api", ""},
		{"secret", func(w *ghx.Writer) error { return w.SetSecret(context.Background(), "me/api", "TF_API_TOKEN", secret) },
			"secret set TF_API_TOKEN --repo github.com/me/api", secret},
	} {
		t.Run(tc.name, func(t *testing.T) {
			log := filepath.Join(t.TempDir(), "log")
			t.Setenv("FAKE_GH_LOG", log)
			t.Setenv("FAKE_GH_STDIN", log+"-stdin")
			if err := tc.do(ghx.NewWriter(fake(t, "ok"))); err != nil {
				t.Fatal(err)
			}
			called, _ := os.ReadFile(log)
			stdin, _ := os.ReadFile(log + "-stdin")
			if !strings.HasPrefix(string(called), tc.args+" | prompt=1") || string(stdin) != tc.stdin {
				t.Errorf("gh called as %q with input %q", called, stdin)
			}
			err := tc.do(ghx.NewWriter(fake(t, "refused-set")))
			if err == nil || strings.Contains(err.Error(), secret) || !strings.Contains(err.Error(), "HTTP 403") {
				t.Errorf("error = %v", err)
			}
		})
	}
}

// gh asks on the terminal, so its prompt must be on and its output shown.
func TestWriter_AskSecret(t *testing.T) {
	log := filepath.Join(t.TempDir(), "log")
	t.Setenv("FAKE_GH_LOG", log)
	t.Setenv("FAKE_GH_STDIN", log+"-stdin")
	t.Setenv("GH_PROMPT_DISABLED", "1")
	var out bytes.Buffer
	if err := ghx.NewWriter(fake(t, "Paste your secret")).AskSecret(context.Background(), "me/api", "TF_GITHUB_TOKEN", strings.NewReader("typed"), &out); err != nil {
		t.Fatal(err)
	}
	called, _ := os.ReadFile(log)
	stdin, _ := os.ReadFile(log + "-stdin")
	if !strings.HasPrefix(string(called), "secret set TF_GITHUB_TOKEN --repo github.com/me/api | prompt=unset ") || string(stdin) != "typed" || out.String() != "Paste your secret" {
		t.Errorf("gh called as %q with input %q and output %q", called, stdin, out.String())
	}
	if err := ghx.NewWriter(fake(t, "refused")).AskSecret(context.Background(), "me/api", "X", strings.NewReader(""), &out); err == nil {
		t.Error("no error when gh fails")
	}
}
