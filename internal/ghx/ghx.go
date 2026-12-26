// Package ghx asks GitHub about a repository through the user's own gh: only
// GET requests to fixed paths, never through a shell, always with a timeout
// and without prompts. It never sees gh's token. Writer is the exception that
// changes something: a repository's Actions variables and secrets, and pull
// requests.
package ghx

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"regexp"
	"slices"
	"time"
)

// DefaultTimeout bounds each gh call.
const DefaultTimeout = 10 * time.Second

// Runner runs gh.
type Runner struct {
	Bin     string
	Timeout time.Duration
}

// NewRunner returns a Runner for the gh on PATH.
func NewRunner() *Runner {
	return &Runner{Bin: "gh", Timeout: DefaultTimeout}
}

// Run is a finished workflow run.
type Run struct {
	Passed bool
	// Date is the day it started, in UTC (YYYY-MM-DD).
	Date string
	URL  string
}

// errStatus is GitHub's answer when it is not a success.
type errStatus string

func (e errStatus) Error() string {
	if e != "403" && e != "404" {
		return "GitHub answered with HTTP " + string(e)
	}
	return "GitHub refused (HTTP " + string(e) + "): the account gh uses may lack access"
}

// Errors are the same text for the same cause, whatever the repository, so
// that a caller can report a shared cause once.
var (
	errMissing     = errors.New("gh is not installed")
	errSignedOut   = errors.New("gh is not signed in: run gh auth login")
	errUnreachable = errors.New("GitHub cannot be reached")
	errSlow        = errors.New("GitHub did not answer in time")
	errUnreadable  = errors.New("gh gave an answer frip cannot read")
)

// exitSignedOut is gh's exit code when it has no login.
const exitSignedOut = 4

var httpStatus = regexp.MustCompile(`\bHTTP (\d{3})\b`)

const allowEscapes = "--allow-escape-sequences"

// raw asks for path and returns the answer. options are further options of gh
// api.
func (r *Runner) raw(ctx context.Context, path string, options ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, r.Timeout)
	defer cancel()
	args := append(append([]string{"api", "--method", "GET", "--hostname", "github.com"}, options...), path)
	cmd := exec.CommandContext(ctx, r.Bin, args...)
	// No questions, and no colours in the JSON.
	cmd.Env = append(os.Environ(), "GH_PROMPT_DISABLED=1", "GH_NO_UPDATE_NOTIFIER=1", "GH_FORCE_TTY=", "CLICOLOR_FORCE=")
	cmd.WaitDelay = time.Second // a child of gh may keep the output open
	out, err := cmd.Output()
	if err != nil && errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return nil, errSlow
	}
	if err != nil {
		// Newer versions of gh refuse to print colour codes, which a log has,
		// without this option, and older ones do not know it. frip only reads
		// the answer, so they do no harm.
		var exit *exec.ExitError
		if errors.As(err, &exit) && bytes.Contains(exit.Stderr, []byte(allowEscapes)) && !slices.Contains(args, allowEscapes) {
			return r.raw(ctx, path, append(options, allowEscapes)...)
		}
		return nil, cause(err)
	}
	return out, nil
}

// get is raw, calling decode for each page of a JSON answer.
func (r *Runner) get(ctx context.Context, path string, decode func(*json.Decoder) error, args ...string) error {
	out, err := r.raw(ctx, path, args...)
	if err != nil {
		return err
	}
	dec := json.NewDecoder(bytes.NewReader(out))
	for page := 0; ; page++ {
		err := decode(dec)
		if errors.Is(err, io.EOF) && page > 0 {
			return nil
		}
		if err != nil {
			return errUnreadable // the reason could quote the answer
		}
	}
}

// cause says why gh failed, without repeating its output.
func cause(err error) error {
	if errors.Is(err, exec.ErrNotFound) {
		return errMissing
	}
	var exit *exec.ExitError
	if !errors.As(err, &exit) {
		return errUnreachable
	}
	if exit.ExitCode() == exitSignedOut {
		return errSignedOut
	}
	m := httpStatus.FindSubmatch(exit.Stderr)
	switch {
	case m == nil:
		return errUnreachable
	case string(m[1]) == "401":
		return errSignedOut
	default:
		return errStatus(m[1])
	}
}

type named struct {
	Name string `json:"name"`
}

func names(list []named) []string {
	out := make([]string, 0, len(list))
	for _, n := range list {
		out = append(out, n.Name)
	}
	return out
}

// Variables lists the names of repo's Actions variables ("owner/name").
func (r *Runner) Variables(ctx context.Context, repo string) ([]string, error) {
	var out []string
	err := r.eachVariable(ctx, repo, func(name, _ string) { out = append(out, name) })
	return out, err
}

// VariableValues are repo's Actions variables with their values.
func (r *Runner) VariableValues(ctx context.Context, repo string) (map[string]string, error) {
	out := map[string]string{}
	err := r.eachVariable(ctx, repo, func(name, value string) { out[name] = value })
	return out, err
}

func (r *Runner) eachVariable(ctx context.Context, repo string, do func(name, value string)) error {
	return r.get(ctx, "repos/"+repo+"/actions/variables?per_page=30", func(d *json.Decoder) error {
		var page struct {
			Variables []struct {
				Name  string `json:"name"`
				Value string `json:"value"`
			} `json:"variables"`
		}
		err := d.Decode(&page)
		for _, v := range page.Variables {
			do(v.Name, v.Value)
		}
		return err
	}, "--paginate")
}

// Secrets lists the names of repo's Actions secrets.
func (r *Runner) Secrets(ctx context.Context, repo string) ([]string, error) {
	var out []string
	err := r.get(ctx, "repos/"+repo+"/actions/secrets?per_page=100", func(d *json.Decoder) error {
		var page struct {
			Secrets []named `json:"secrets"`
		}
		err := d.Decode(&page)
		out = append(out, names(page.Secrets)...)
		return err
	}, "--paginate")
	return out, err
}

// LastPushRun returns the newest run of a workflow file that a push started
// and that succeeded or failed, nil when there is none in the last 100.
func (r *Runner) LastPushRun(ctx context.Context, repo, workflow string) (*Run, error) {
	var last *Run
	path := fmt.Sprintf("repos/%s/actions/workflows/%s/runs?event=push&per_page=100", repo, workflow)
	err := r.get(ctx, path, func(d *json.Decoder) error {
		var page struct {
			Runs []struct {
				Conclusion string    `json:"conclusion"`
				Started    time.Time `json:"run_started_at"`
				URL        string    `json:"html_url"`
			} `json:"workflow_runs"`
		}
		if err := d.Decode(&page); err != nil {
			return err
		}
		for _, run := range page.Runs { // newest first
			switch run.Conclusion {
			case "success", "failure", "timed_out", "startup_failure":
			default:
				continue
			}
			if last == nil {
				last = &Run{Passed: run.Conclusion == "success", Date: run.Started.UTC().Format(time.DateOnly), URL: run.URL}
			}
		}
		return nil
	})
	if status := errStatus(""); errors.As(err, &status) && status == "404" {
		return nil, nil // the workflow has not reached the default branch
	}
	return last, err
}
