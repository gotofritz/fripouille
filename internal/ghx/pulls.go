package ghx

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os/exec"
	"regexp"
	"slices"
	"strings"
)

// PlanState is how far a pull request's Terraform plan is, and what it says.
type PlanState int

// The states of a plan.
const (
	// PlanWaiting is not started, or not finished.
	PlanWaiting PlanState = iota
	PlanFailed
	// PlanChanges is any finished plan that does not say it is empty.
	PlanChanges
	PlanEmpty
)

// Plan is the Terraform plan of a commit of a pull request.
type Plan struct {
	State PlanState
	// URL is the page of the workflow run; empty before it starts.
	URL string
}

// PullRequest is what opening one takes.
type PullRequest struct {
	Head  string `json:"head"`
	Base  string `json:"base"`
	Title string `json:"title"`
	Body  string `json:"body"`
}

// SignedIn returns why gh cannot be used, or nil.
func (r *Runner) SignedIn(ctx context.Context) error {
	_, err := r.raw(ctx, "rate_limit")
	return err
}

// OpenPulls are the addresses of repo's open pull requests from its own
// branches whose names start with one of prefixes.
func (r *Runner) OpenPulls(ctx context.Context, repo string, prefixes ...string) ([]string, error) {
	type repository struct {
		FullName string `json:"full_name"`
	}
	var out []string
	err := r.get(ctx, "repos/"+repo+"/pulls?state=open&per_page=100", func(d *json.Decoder) error {
		var page []struct {
			URL  string `json:"html_url"`
			Head struct {
				Ref  string     `json:"ref"`
				Repo repository `json:"repo"` // null when the fork is gone
			} `json:"head"`
			Base struct {
				Repo repository `json:"repo"`
			} `json:"base"`
		}
		err := d.Decode(&page)
		for _, p := range page {
			ours := slices.ContainsFunc(prefixes, func(prefix string) bool { return strings.HasPrefix(p.Head.Ref, prefix) })
			if ours && p.Head.Repo == p.Base.Repo {
				out = append(out, p.URL)
			}
		}
		return err
	}, "--paginate")
	return out, err
}

// RequiredChecks are the names of the checks that repo's rulesets require
// before a merge into branch.
func (r *Runner) RequiredChecks(ctx context.Context, repo, branch string) ([]string, error) {
	var out []string
	path := fmt.Sprintf("repos/%s/rules/branches/%s?per_page=100", repo, url.PathEscape(branch))
	err := r.get(ctx, path, func(d *json.Decoder) error {
		var page []struct {
			Parameters struct {
				Checks []struct {
					Context string `json:"context"`
				} `json:"required_status_checks"`
			} `json:"parameters"`
		}
		err := d.Decode(&page)
		for _, rule := range page {
			for _, c := range rule.Parameters.Checks {
				out = append(out, c.Context)
			}
		}
		return err
	}, "--paginate")
	return out, err
}

// planJob is the job that plans, in the workflow of the settings unit.
const planJob = "plan"

// emptyPlan is Terraform's own line in a job's log, after the time.
var emptyPlan = regexp.MustCompile(`(?m)^(\S+ )?No changes\. Your infrastructure matches the configuration\.`)

// Plan reads the plan that workflow made for commit in a pull request.
func (r *Runner) Plan(ctx context.Context, repo, workflow, commit string) (Plan, error) {
	var runs struct {
		Runs []struct {
			ID         int64  `json:"id"`
			URL        string `json:"html_url"`
			Status     string `json:"status"`
			Conclusion string `json:"conclusion"`
		} `json:"workflow_runs"`
	}
	path := fmt.Sprintf("repos/%s/actions/workflows/%s/runs?event=pull_request&head_sha=%s&per_page=1", repo, workflow, commit)
	if err := r.get(ctx, path, func(d *json.Decoder) error { return d.Decode(&runs) }); err != nil {
		return Plan{}, err
	}
	if len(runs.Runs) == 0 {
		return Plan{State: PlanWaiting}, nil
	}
	run := runs.Runs[0]
	switch {
	case run.Status != "completed":
		return Plan{State: PlanWaiting, URL: run.URL}, nil
	case run.Conclusion != "success":
		return Plan{State: PlanFailed, URL: run.URL}, nil
	}
	plan := Plan{State: PlanChanges, URL: run.URL}
	var jobs struct {
		Jobs []struct {
			ID   int64  `json:"id"`
			Name string `json:"name"`
		} `json:"jobs"`
	}
	path = fmt.Sprintf("repos/%s/actions/runs/%d/jobs?per_page=100", repo, run.ID)
	if err := r.get(ctx, path, func(d *json.Decoder) error { return d.Decode(&jobs) }); err != nil {
		return plan, err
	}
	for _, job := range jobs.Jobs {
		if job.Name != planJob {
			continue
		}
		log, err := r.raw(ctx, fmt.Sprintf("repos/%s/actions/jobs/%d/logs", repo, job.ID))
		if err != nil {
			return plan, err
		}
		if emptyPlan.Match(log) {
			plan.State = PlanEmpty
		}
	}
	return plan, nil
}

// OpenPullRequest opens pr in repo and returns its address.
func (w *Writer) OpenPullRequest(ctx context.Context, repo string, pr PullRequest) (string, error) {
	body, err := json.Marshal(pr)
	if err != nil {
		return "", fmt.Errorf("pull request: %w", err)
	}
	out, err := w.call(ctx, string(body), "api", "--method", "POST", "--hostname", "github.com", "--input", "-", "repos/"+repo+"/pulls")
	if err != nil {
		return "", cause(err)
	}
	var got struct {
		URL string `json:"html_url"`
	}
	if err := json.Unmarshal(out, &got); err != nil || got.URL == "" {
		return "", errUnreadable
	}
	return got.URL, nil
}

// MergeWhenReady lets GitHub squash-merge the pull request at url once its
// required checks pass, provided commit is its latest. Without a required
// check that is missing, gh merges it at once.
func (w *Writer) MergeWhenReady(ctx context.Context, url, commit string) error {
	_, err := w.call(ctx, "", "pr", "merge", "--auto", "--squash", "--match-head-commit", commit, url)
	var exit *exec.ExitError
	if !errors.As(err, &exit) || exit.ExitCode() == exitSignedOut {
		if err == nil {
			return nil
		}
		return cause(err)
	}
	// gh pr merge talks GraphQL, whose errors have a text and no status.
	if _, reason, ok := bytes.Cut(exit.Stderr, []byte("GraphQL: ")); ok {
		line, _, _ := strings.Cut(string(reason), "\n")
		line, _, _ = strings.Cut(line, " (")
		return errors.New("GitHub refused: " + strings.TrimSpace(line))
	}
	return cause(err)
}

// LatestCommit is the full id of the newest commit of repo's branch.
func (r *Runner) LatestCommit(ctx context.Context, repo, branch string) (string, error) {
	var got struct {
		Commit struct {
			SHA string `json:"sha"`
		} `json:"commit"`
	}
	path := fmt.Sprintf("repos/%s/branches/%s", repo, url.PathEscape(branch))
	if err := r.get(ctx, path, func(d *json.Decoder) error { return d.Decode(&got) }); err != nil {
		return "", err
	}
	if got.Commit.SHA == "" {
		return "", errUnreadable
	}
	return got.Commit.SHA, nil
}
