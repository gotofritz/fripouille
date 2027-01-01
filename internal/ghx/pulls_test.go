package ghx_test

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/gotofritz/fripouille/internal/ghx"
)

func TestRunner_SignedIn(t *testing.T) {
	if err := fake(t, `{"rate":{}}`).SignedIn(context.Background()); err != nil {
		t.Errorf("SignedIn() = %v", err)
	}
	if err := fake(t, "signed-out").SignedIn(context.Background()); err == nil || !strings.Contains(err.Error(), "gh auth login") {
		t.Errorf("signed out: %v", err)
	}
}

// @openspec update#provision-still-open
// @openspec update#registration-still-open
// @openspec adopt#update-still-open
// @openspec adopt#one-open-pull-request-at-a-time#registration-still-open
func TestRunner_OpenPulls(t *testing.T) {
	pull := func(url, ref, from string) string {
		return `{"html_url":"` + url + `","head":{"ref":"` + ref + `","repo":` + from + `},"base":{"repo":{"full_name":"me/api"}}}`
	}
	r := fake(t, "["+pull("u1", "feature", `{"full_name":"me/api"}`)+","+pull("u2", "frip/update-x-1", `{"full_name":"other/api"}`)+"]"+
		"["+pull("u3", "frip/update-x-2", `{"full_name":"me/api"}`)+","+pull("u4", "frip/update-x-3", "null")+","+pull("u5", "frip/provision-x", `{"full_name":"me/api"}`)+"]")
	got, err := r.OpenPulls(context.Background(), "me/api", "frip/update-", "frip/provision-")
	if err != nil || !reflect.DeepEqual(got, []string{"u3", "u5"}) {
		t.Errorf("OpenPulls() = %v, %v; want the repository's own u3 and u5", got, err)
	}
}

func TestRunner_RequiredChecks(t *testing.T) {
	r := fake(t, `[{"type":"deletion"},{"type":"required_status_checks","parameters":{"required_status_checks":[{"context":"qa"}]}}]`)
	if got, err := r.RequiredChecks(context.Background(), "me/api", "main"); err != nil || !reflect.DeepEqual(got, []string{"qa"}) {
		t.Errorf("RequiredChecks() = %v, %v", got, err)
	}
	if got, err := fake(t, `[]`).RequiredChecks(context.Background(), "me/api", "main"); err != nil || len(got) != 0 {
		t.Errorf("without rules = %v, %v", got, err)
	}
}

func TestRunner_Plan(t *testing.T) {
	const url = "https://github.com/me/api/actions/runs/5"
	for _, tc := range []struct {
		name, run, log string
		want           ghx.Plan
	}{
		{"not started", "", "", ghx.Plan{State: ghx.PlanWaiting}},
		{"running", `"status":"in_progress","conclusion":null`, "", ghx.Plan{State: ghx.PlanWaiting, URL: url}},
		{"failed", `"status":"completed","conclusion":"failure"`, "", ghx.Plan{State: ghx.PlanFailed, URL: url}},
		{"no changes", `"status":"completed","conclusion":"success"`,
			"2026-12-26T01:25:53.63Z No changes. Your infrastructure matches the configuration.\n", ghx.Plan{State: ghx.PlanEmpty, URL: url}},
		{"colours in the log", `"status":"completed","conclusion":"success"`,
			"2026-12-26T01:25:52Z \x1b[36;1mterraform plan\x1b[0m\n2026-12-26T01:25:53.63Z No changes. Your infrastructure matches the configuration.\n", ghx.Plan{State: ghx.PlanEmpty, URL: url}},
		{"changes", `"status":"completed","conclusion":"success"`,
			"2026-12-26T01:25:53.63Z   # a will be updated\n2026-12-26T01:25:53.64Z Plan: 0 to add, 1 to change, 0 to destroy.\n", ghx.Plan{State: ghx.PlanChanges, URL: url}},
		{"the words elsewhere", `"status":"completed","conclusion":"success"`,
			"2026-12-26T01:25:53.63Z   + description = \"No changes. Your infrastructure matches the configuration.\"\n", ghx.Plan{State: ghx.PlanChanges, URL: url}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			runs := `{"workflow_runs":[]}`
			if tc.run != "" {
				runs = `{"workflow_runs":[{"id":5,"html_url":"` + url + `",` + tc.run + `}]}`
			}
			answers, err := json.Marshal(map[string]string{
				"/runs?event=pull_request&head_sha=abc&per_page=1": runs,
				"/actions/runs/5/jobs?per_page=100":                `{"jobs":[{"id":8,"name":"apply"},{"id":9,"name":"plan"}]}`,
				"/actions/jobs/9/logs":                             tc.log,
			})
			if err != nil {
				t.Fatal(err)
			}
			t.Setenv("FAKE_GH_ANSWERS", string(answers))
			got, err := fake(t, "answers").Plan(context.Background(), "me/api", "terraform.yml", "abc")
			if err != nil || got != tc.want {
				t.Errorf("Plan() = %+v, %v; want %+v", got, err, tc.want)
			}
		})
	}
	if _, err := fake(t, "broken").Plan(context.Background(), "me/api", "terraform.yml", "abc"); err == nil {
		t.Error("no error when GitHub fails")
	}
}

func TestWriter_OpenPullRequest(t *testing.T) {
	log := filepath.Join(t.TempDir(), "log")
	t.Setenv("FAKE_GH_LOG", log)
	t.Setenv("FAKE_GH_STDIN", log+"-stdin")
	w := ghx.NewWriter(fake(t, `{"html_url":"https://github.com/me/api/pull/3"}`))
	got, err := w.OpenPullRequest(context.Background(), "me/api", ghx.PullRequest{Head: "frip/update-x-1", Base: "main", Title: "chore: x", Body: "a \"b\"\n"})
	if err != nil || got != "https://github.com/me/api/pull/3" {
		t.Errorf("OpenPullRequest() = %q, %v", got, err)
	}
	called, _ := os.ReadFile(log)
	if !strings.HasPrefix(string(called), "api --method POST --hostname github.com --input - repos/me/api/pulls | prompt=1") {
		t.Errorf("gh called as %q", called)
	}
	var sent map[string]string
	stdin, _ := os.ReadFile(log + "-stdin")
	if err := json.Unmarshal(stdin, &sent); err != nil {
		t.Fatal(err)
	}
	if want := map[string]string{"head": "frip/update-x-1", "base": "main", "title": "chore: x", "body": "a \"b\"\n"}; !reflect.DeepEqual(sent, want) {
		t.Errorf("sent %v, want %v", sent, want)
	}
	if _, err := ghx.NewWriter(fake(t, "refused")).OpenPullRequest(context.Background(), "me/api", ghx.PullRequest{}); err == nil {
		t.Error("no error when GitHub refuses")
	}
}

func TestWriter_MergeWhenReady(t *testing.T) {
	log := filepath.Join(t.TempDir(), "log")
	t.Setenv("FAKE_GH_LOG", log)
	const url = "https://github.com/me/api/pull/3"
	if err := ghx.NewWriter(fake(t, "ok")).MergeWhenReady(context.Background(), url, "abc"); err != nil {
		t.Fatal(err)
	}
	if called, _ := os.ReadFile(log); !strings.HasPrefix(string(called), "pr merge --auto --squash --match-head-commit abc "+url+" | prompt=1") {
		t.Errorf("gh called as %q", called)
	}
	err := ghx.NewWriter(fake(t, "no-auto-merge")).MergeWhenReady(context.Background(), url, "abc")
	if err == nil || err.Error() != "GitHub refused: Auto merge is not allowed for this repository" {
		t.Errorf("error = %v", err)
	}
	if err := ghx.NewWriter(fake(t, "signed-out")).MergeWhenReady(context.Background(), url, "abc"); err == nil || !strings.Contains(err.Error(), "gh auth login") {
		t.Errorf("signed out: %v", err)
	}
}

func TestRunner_LatestCommit(t *testing.T) {
	t.Setenv("FAKE_GH_ANSWERS", `{"repos/me/api/branches/release%2F1":"{\"name\":\"release/1\",\"commit\":{\"sha\":\"abc\"}}"}`)
	if got, err := fake(t, "answers").LatestCommit(context.Background(), "me/api", "release/1"); err != nil || got != "abc" {
		t.Errorf("LatestCommit() = %q, %v, want abc", got, err)
	}
	if _, err := fake(t, `{}`).LatestCommit(context.Background(), "me/api", "main"); err == nil {
		t.Error("no error for an answer with no commit")
	}
	if _, err := fake(t, "not-found").LatestCommit(context.Background(), "me/api", "main"); err == nil {
		t.Error("no error when GitHub refuses")
	}
}
