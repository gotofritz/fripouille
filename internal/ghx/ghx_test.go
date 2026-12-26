package ghx_test

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/gotofritz/fripouille/internal/ghx"
)

// The test binary stands in for gh, so the tests run on every platform and
// never reach GitHub: FAKE_GH says how it answers.
func TestMain(m *testing.M) {
	if mode := os.Getenv("FAKE_GH"); mode != "" {
		os.Exit(fakeGH(mode))
	}
	os.Exit(m.Run())
}

func fakeGH(mode string) int {
	if log := os.Getenv("FAKE_GH_LOG"); log != "" {
		disabled, set := os.LookupEnv("GH_PROMPT_DISABLED") // gh only looks whether it is there
		if !set {
			disabled = "unset"
		}
		line := strings.Join(os.Args[1:], " ") + " | prompt=" + disabled + " tty=" + os.Getenv("GH_FORCE_TTY")
		if err := os.WriteFile(log, []byte(line), 0o600); err != nil {
			return 9
		}
	}
	if in := os.Getenv("FAKE_GH_STDIN"); in != "" {
		data, err := io.ReadAll(os.Stdin)
		if err != nil || os.WriteFile(in, data, 0o600) != nil {
			return 9
		}
	}
	switch mode {
	case "rulesets":
		if strings.HasSuffix(os.Args[len(os.Args)-1], "/rulesets/7") {
			fmt.Print(`{"id":7,"name":"main","conditions":{"ref_name":{"include":["~DEFAULT_BRANCH"],"exclude":["refs/heads/x"]}},"rules":[{"type":"deletion"},` +
				`{"type":"required_status_checks","parameters":{"required_status_checks":[{"context":"qa"},{"context":"title"}]}}]}`)
			return 0
		}
		fmt.Print(`[{"id":7,"name":"main","target":"branch"},{"id":8,"name":"tags","target":"tag"}]`)
		return 0
	case "signed-out":
		fmt.Fprintln(os.Stderr, "To get started with GitHub CLI, please run:  gh auth login")
		return 4
	case "bad-token":
		fmt.Fprintln(os.Stderr, "gh: Bad credentials (HTTP 401)")
		return 1
	case "offline":
		fmt.Fprintln(os.Stderr, "error connecting to api.github.com")
		return 1
	case "refused":
		fmt.Println(`{"message":"Must have admin rights"}`)
		fmt.Fprintln(os.Stderr, "gh: Must have admin rights to Repository. (HTTP 403)")
		return 1
	case "refused-set":
		fmt.Fprintln(os.Stderr, "failed to set variable \"A\": HTTP 403: Resource not accessible (https://api.github.com/repos/me/api)")
		return 1
	case "not-found":
		fmt.Fprintln(os.Stderr, "gh: Not Found (HTTP 404)")
		return 1
	case "broken":
		fmt.Fprintln(os.Stderr, "gh: Bad Gateway (HTTP 502)")
		return 1
	case "no-auto-merge":
		fmt.Fprintln(os.Stderr, "GraphQL: Auto merge is not allowed for this repository (enablePullRequestAutoMerge)")
		return 1
	case "answers": // by the end of the path
		var answers map[string]string
		if json.Unmarshal([]byte(os.Getenv("FAKE_GH_ANSWERS")), &answers) != nil {
			return 9
		}
		for end, answer := range answers {
			if strings.HasSuffix(os.Args[len(os.Args)-1], end) {
				// As newer versions of gh do.
				if strings.Contains(answer, "\x1b") && !slices.Contains(os.Args, "--allow-escape-sequences") {
					fmt.Fprintln(os.Stderr, "the response contains terminal escape sequences; pass --allow-escape-sequences to output it anyway")
					return 1
				}
				fmt.Print(answer)
				return 0
			}
		}
		return 9
	case "slow":
		time.Sleep(20 * time.Second)
		return 0
	}
	fmt.Print(mode) // the answer itself
	return 0
}

func fake(t *testing.T, mode string) *ghx.Runner {
	t.Helper()
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("FAKE_GH", mode)
	return &ghx.Runner{Bin: exe, Timeout: 10 * time.Second}
}

func TestRunner_names(t *testing.T) {
	log := filepath.Join(t.TempDir(), "log")
	t.Setenv("FAKE_GH_LOG", log)
	t.Setenv("GH_FORCE_TTY", "1") // would colour the JSON

	// gh prints one object after the other when there are several pages.
	r := fake(t, `{"total_count":2,"variables":[{"name":"TF_WORKSPACE","value":"my-workspace"}]}{"total_count":2,"variables":[{"name":"OTHER","value":"x"}]}`)
	got, err := r.Variables(context.Background(), "me/api")
	if want := []string{"TF_WORKSPACE", "OTHER"}; err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("Variables() = %v, %v; want %v", got, err, want)
	}
	called, _ := os.ReadFile(log)
	want := "api --method GET --hostname github.com --paginate repos/me/api/actions/variables?per_page=30 | prompt=1 tty="
	if string(called) != want {
		t.Errorf("gh called as\n%s\nwant\n%s", called, want)
	}

	r = fake(t, `{"total_count":1,"secrets":[{"name":"TF_API_TOKEN"}]}`)
	got, err = r.Secrets(context.Background(), "me/api")
	if want := []string{"TF_API_TOKEN"}; err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("Secrets() = %v, %v; want %v", got, err, want)
	}
	called, _ = os.ReadFile(log)
	if !strings.Contains(string(called), " repos/me/api/actions/secrets?per_page=100 ") {
		t.Errorf("gh called as %s", called)
	}
}

func TestRunner_LastPushRun(t *testing.T) {
	run := func(conclusion string, day int) string {
		return fmt.Sprintf(`{"conclusion":%s,"run_started_at":"2027-03-%02dT10:00:00Z","html_url":"https://github.com/r/%d"}`, conclusion, day, day)
	}
	for _, tc := range []struct {
		name string
		runs []string
		want *ghx.Run
	}{
		{"none", nil, nil},
		{"passed", []string{run(`"success"`, 9), run(`"failure"`, 8)}, &ghx.Run{Passed: true, Date: "2027-03-09", URL: "https://github.com/r/9"}},
		{"unfinished, skipped and cancelled do not count", []string{run("null", 9), run(`"skipped"`, 8), run(`"cancelled"`, 7), run(`"failure"`, 6)}, &ghx.Run{Date: "2027-03-06", URL: "https://github.com/r/6"}},
		{"timed out", []string{run(`"timed_out"`, 5)}, &ghx.Run{Date: "2027-03-05", URL: "https://github.com/r/5"}},
		{"never started", []string{run(`"startup_failure"`, 5)}, &ghx.Run{Date: "2027-03-05", URL: "https://github.com/r/5"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			log := filepath.Join(t.TempDir(), "log")
			t.Setenv("FAKE_GH_LOG", log)
			r := fake(t, `{"workflow_runs":[`+strings.Join(tc.runs, ",")+`]}`)
			got, err := r.LastPushRun(context.Background(), "me/api", "terraform.yml")
			if err != nil || !reflect.DeepEqual(got, tc.want) {
				t.Errorf("LastPushRun() = %+v, %v; want %+v", got, err, tc.want)
			}
			called, _ := os.ReadFile(log)
			if !strings.Contains(string(called), " repos/me/api/actions/workflows/terraform.yml/runs?event=push&per_page=100 ") || strings.Contains(string(called), "--paginate") {
				t.Errorf("gh called as %s", called)
			}
		})
	}
}

// GitHub does not know a workflow that never reached the default branch.
func TestRunner_LastPushRun_unknownWorkflow(t *testing.T) {
	got, err := fake(t, "not-found").LastPushRun(context.Background(), "me/api", "terraform.yml")
	if got != nil || err != nil {
		t.Errorf("LastPushRun() = %+v, %v; want no run and no error", got, err)
	}
}

func TestRunner_errors(t *testing.T) {
	for _, tc := range []struct{ mode, want string }{
		{"signed-out", "gh is not signed in: run gh auth login"},
		{"bad-token", "gh is not signed in: run gh auth login"},
		{"offline", "GitHub cannot be reached"},
		{"slow", "GitHub did not answer in time"},
		{"refused", "GitHub refused (HTTP 403)"},
		{"not-found", "GitHub refused (HTTP 404)"},
		{"broken", "GitHub answered with HTTP 502"},
		{"no json", "gh gave an answer frip cannot read"},
	} {
		t.Run(tc.mode, func(t *testing.T) {
			r := fake(t, tc.mode)
			if tc.mode == "slow" {
				r.Timeout = 200 * time.Millisecond
			}
			start := time.Now()
			_, err := r.Secrets(context.Background(), "me/api")
			if err == nil || !strings.HasPrefix(err.Error(), tc.want) {
				t.Errorf("error = %v, want %q", err, tc.want)
			}
			if time.Since(start) > 8*time.Second {
				t.Error("the timeout did not stop gh")
			}
		})
	}
	t.Run("missing", func(t *testing.T) {
		r := &ghx.Runner{Bin: "no-such-gh", Timeout: time.Second}
		if _, err := r.Variables(context.Background(), "me/api"); err == nil || err.Error() != "gh is not installed" {
			t.Errorf("error = %v", err)
		}
	})
	if r := ghx.NewRunner(); r.Bin != "gh" || r.Timeout != ghx.DefaultTimeout {
		t.Errorf("NewRunner() = %+v", r)
	}
}
