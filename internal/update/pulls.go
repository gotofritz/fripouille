package update

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/gotofritz/fripouille/internal/ghx"
	"github.com/gotofritz/fripouille/internal/gitx"
	"github.com/gotofritz/fripouille/internal/strand"
)

// branchPrefix starts the name of every update's branch.
const branchPrefix = "frip/update-"

// Merge looks at the Terraform plans every planPoll, for planPatience in all.
const (
	planPoll     = 10 * time.Second
	planPatience = 5 * time.Minute
	// planTries is how often in a row reading a plan may fail: a run's log
	// can be out of reach just after it finishes.
	planTries = 3
)

// GitHub is what Make, Open and Merge ask of GitHub.
type GitHub interface {
	SignedIn(ctx context.Context) error
	Repository(ctx context.Context, repo string) (ghx.Repository, error)
	OpenPulls(ctx context.Context, repo, prefix string) ([]string, error)
	RequiredChecks(ctx context.Context, repo, branch string) ([]string, error)
	Plan(ctx context.Context, repo, workflow, commit string) (ghx.Plan, error)
	OpenPullRequest(ctx context.Context, repo string, pr ghx.PullRequest) (string, error)
	MergeWhenReady(ctx context.Context, url, commit string) error
}

// Pull is a pull request that Open opened.
type Pull struct {
	// Name is the instance's; Repo, Base and Workflow are as in its plan.
	Name, Repo, Base, Workflow string
	// Commit is the one commit of the pull request.
	Commit string
	URL    string
}

// Outcome is what Merge decided about one pull request.
type Outcome struct {
	Pull Pull
	// Merges is true when GitHub merges it once its checks pass.
	Merges bool
	// Reason is why it is left open.
	Reason string
	// PlanURL is the page of its Terraform plan, if there is one.
	PlanURL string
}

// startOnGitHub finds ip's repository on GitHub and fetches the commit to
// plan from. It leaves ip.Head empty when there is nothing to plan.
func startOnGitHub(ctx context.Context, opts Options, w *gitx.Writer, ip *InstancePlan) error {
	origin := opts.Git.Facts(ctx, ip.Dir).GitHub
	if origin == "" {
		ip.Warnings = append(ip.Warnings, "skipping "+ip.Name+": its origin is not on GitHub")
		return nil
	}
	repo, err := opts.GitHub.Repository(ctx, origin)
	if err != nil {
		return err
	}
	// The origin may still have the name from before a rename.
	ip.Repo, ip.Base = repo.FullName, repo.DefaultBranch
	open, err := opts.GitHub.OpenPulls(ctx, ip.Repo, branchPrefix)
	if err != nil {
		return err
	}
	if len(open) > 0 {
		ip.OpenPull = open[0]
		return nil
	}
	ip.Head, err = w.Fetch(ctx, ip.Dir, ip.Base)
	return err
}

// settingsWorkflow is the workflow that a push starts to put the unit called
// key into effect; empty when there is none.
func settingsWorkflow(key string) string {
	name, unit, _ := strings.Cut(key, "/")
	for _, s := range strand.All() {
		if n, ok := s.(strand.Needer); ok && s.Name() == name {
			needs, _ := n.Needs(unit)
			return needs.Workflow
		}
	}
	return ""
}

// Open pushes ip's files as one commit on a new branch and opens a pull
// request from it. It changes nothing in the local copy that the user sees.
func Open(ctx context.Context, opts Options, ip InstancePlan) (Pull, error) {
	w := gitx.NewWriter(opts.Git)
	taken, err := w.RemoteBranches(ctx, ip.Dir, branchPrefix)
	if err != nil {
		return Pull{}, err
	}
	pr := ghx.PullRequest{Head: freeBranch(opts.Now(), taken), Base: ip.Base, Title: commitMessage(ip), Body: description(ip)}
	pull := Pull{Name: ip.Name, Repo: ip.Repo, Base: ip.Base, Workflow: ip.Workflow}
	if pull.Commit, err = w.CommitFiles(ctx, ip.Dir, ip.Head, ip.Files, pr.Title); err != nil {
		return Pull{}, err
	}
	if err := w.PushNew(ctx, ip.Dir, pull.Commit, pr.Head); err != nil {
		return Pull{}, fmt.Errorf("push %s: %w", pr.Head, err)
	}
	if pull.URL, err = opts.GitHub.OpenPullRequest(ctx, ip.Repo, pr); err != nil {
		return Pull{}, fmt.Errorf("pushed %s, but its pull request could not be opened: %w; open it at https://github.com/%s/compare/%s...%s?expand=1",
			pr.Head, err, ip.Repo, pr.Base, pr.Head)
	}
	return pull, nil
}

func freeBranch(now time.Time, taken []string) string {
	used := map[string]bool{}
	for _, b := range taken {
		used[b] = true
	}
	for n := 1; ; n++ {
		if b := branchName(now, n); !used[b] {
			return b
		}
	}
}

func branchName(now time.Time, n int) string {
	return fmt.Sprintf("%s%s-%d", branchPrefix, now.Format("2006-01-02"), n)
}

func description(ip InstancePlan) string {
	var updated, left strings.Builder
	for _, u := range ip.Units {
		line := fmt.Sprintf("- `%s` %d to %d", u.Key, u.From, u.To)
		if u.Component != "." {
			line += " in `" + u.Component + "`"
		}
		if len(u.Conflicts) > 0 {
			left.WriteString(line + "\n")
		} else {
			updated.WriteString(line + "\n")
		}
	}
	body := "Updates from frip:\n\n" + updated.String()
	if left.Len() > 0 {
		body += "\nLeft out, because they conflict with changes made here:\n\n" + left.String()
	}
	if ip.Workflow != "" {
		body += "\nMerging this applies the repository's settings on GitHub. If the Terraform plan shows changes, read it before you merge.\n"
	}
	return body
}

// Merge lets GitHub merge each pull request once its required checks pass,
// and calls report as soon as each is decided. One that changes settings must
// first have a Terraform plan without changes; Merge waits for those plans.
func Merge(ctx context.Context, opts Options, pulls []Pull, report func(Outcome) error) error {
	deadline := opts.Now().Add(planPatience)
	var waiting []Pull
	failures := map[string]int{}
	for _, p := range pulls {
		if p.Workflow != "" {
			waiting = append(waiting, p)
			continue
		}
		if err := report(mergeOne(ctx, opts, Outcome{Pull: p})); err != nil {
			return err
		}
	}
	for len(waiting) > 0 {
		last := opts.Now().Add(planPoll).After(deadline)
		var still []Pull
		for _, p := range waiting {
			out, state, err := readPlan(ctx, opts, p)
			again := err == nil && state == ghx.PlanWaiting
			if err != nil {
				failures[p.URL]++
				again = failures[p.URL] < planTries
			} else {
				delete(failures, p.URL)
			}
			if again && !last {
				still = append(still, p)
				continue
			}
			if err := ctx.Err(); err != nil {
				return err
			}
			if err := report(out); err != nil {
				return err
			}
		}
		waiting = still
		if len(waiting) > 0 {
			if err := opts.Sleep(ctx, planPoll); err != nil {
				return err
			}
		}
	}
	return nil
}

// readPlan decides on a pull request that changes settings, by what its plan
// says now.
func readPlan(ctx context.Context, opts Options, p Pull) (Outcome, ghx.PlanState, error) {
	plan, err := opts.GitHub.Plan(ctx, p.Repo, p.Workflow, p.Commit)
	out := Outcome{Pull: p, PlanURL: plan.URL}
	if err != nil {
		out.Reason = "its Terraform plan could not be read: " + err.Error()
		return out, plan.State, err
	}
	switch plan.State {
	case ghx.PlanEmpty:
		out = mergeOne(ctx, opts, out)
	case ghx.PlanChanges:
		out.Reason = "its Terraform plan shows changes, so read it first"
	case ghx.PlanFailed:
		out.Reason = "its Terraform plan failed"
	default:
		out.Reason = "its Terraform plan has not finished"
	}
	return out, plan.State, nil
}

// mergeOne sets out's pull request to merge, unless nothing would check it.
func mergeOne(ctx context.Context, opts Options, out Outcome) Outcome {
	checks, err := opts.GitHub.RequiredChecks(ctx, out.Pull.Repo, out.Pull.Base)
	if err == nil && len(checks) == 0 {
		err = errors.New(out.Pull.Base + " requires no checks, so it is for you to merge")
	}
	if err == nil {
		err = opts.GitHub.MergeWhenReady(ctx, out.Pull.URL, out.Pull.Commit)
	}
	if err != nil {
		out.Reason = err.Error()
		return out
	}
	out.Merges = true
	return out
}
