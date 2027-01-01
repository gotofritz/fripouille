// Package pulls opens the pull requests of frip's changes on GitHub and
// decides which of them merge by themselves. It changes nothing in the local
// copy that the user sees.
package pulls

import (
	"context"
	"errors"
	"fmt"
	"time"
	"unicode/utf8"

	"github.com/gotofritz/fripouille/internal/ghx"
	"github.com/gotofritz/fripouille/internal/gitx"
)

// What the names of the branches start with.
const (
	UpdatePrefix    = "frip/update-"
	ProvisionPrefix = "frip/provision-"
	AdoptPrefix     = "frip/adopt-"
	DiscoverPrefix  = "frip/discover-"
	ForgetPrefix    = "frip/forget-"
)

// Merge looks at the Terraform plans every planPoll, for planPatience in all.
const (
	planPoll     = 10 * time.Second
	planPatience = 5 * time.Minute
	// planTries is how often in a row reading a plan may fail, so that one
	// lost connection does not decide.
	planTries = 3
)

// GitHub is what Find, Open and Merge ask of GitHub.
type GitHub interface {
	SignedIn(ctx context.Context) error
	Repository(ctx context.Context, repo string) (ghx.Repository, error)
	OpenPulls(ctx context.Context, repo string, prefixes ...string) ([]string, error)
	RequiredChecks(ctx context.Context, repo, branch string) ([]string, error)
	Plan(ctx context.Context, repo, workflow, commit string) (ghx.Plan, error)
	OpenPullRequest(ctx context.Context, repo string, pr ghx.PullRequest) (string, error)
	MergeWhenReady(ctx context.Context, url, commit string) error
}

// Options says how to reach the repositories and GitHub.
type Options struct {
	Git    *gitx.Runner
	GitHub GitHub
	// Now dates the branch names.
	Now func() time.Time
	// Sleep waits between two looks at the Terraform plans.
	Sleep func(context.Context, time.Duration) error
}

// Start is where a pull request starts from.
type Start struct {
	// Repo is the repository ("owner/name") and Base its default branch.
	Repo, Base string
	// Head is the newest commit of Base; empty when there is an Open one.
	Head string
	// Open is the address of a pull request of frip's that is still open.
	Open string
}

// ErrNoOrigin is why Find has nothing to start from.
var ErrNoOrigin = errors.New("its origin is not on GitHub")

// maxSubject is the limit of the shared title check, pr-title.yml.
const maxSubject = 72

// Subject is long, or short when long has more characters than a commit's
// subject and a pull request's title may have.
func Subject(long, short string) string {
	if utf8.RuneCountInString(long) > maxSubject {
		return short
	}
	return long
}

// Count is n and the noun, such as "7 units".
func Count(n int, noun string) string {
	if n != 1 {
		noun += "s"
	}
	return fmt.Sprintf("%d %s", n, noun)
}

// Change is what Open puts in a pull request.
type Change struct {
	Start
	// Name is the instance's, and Dir its folder.
	Name, Dir string
	// Files are the writes, by slash-separated path; nil content deletes.
	Files map[string][]byte
	// Branch is what the branch's name starts with, before the date.
	Branch      string
	Title, Body string
	// Workflow is the workflow that plans the settings this changes; empty
	// when it changes none.
	Workflow string
	// LeaveOpen is why it is for the user to merge; empty when it is not.
	LeaveOpen string
}

// Pull is a pull request that Open opened.
type Pull struct {
	// These are as in its Change.
	Name, Repo, Base, Workflow, LeaveOpen string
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

// Find looks up the GitHub repository of the instance at dir and fetches the
// commit to start from, unless frip has a pull request open there.
func Find(ctx context.Context, opts Options, dir string) (Start, error) {
	origin := opts.Git.Facts(ctx, dir).GitHub
	if origin == "" {
		return Start{}, ErrNoOrigin
	}
	repo, err := opts.GitHub.Repository(ctx, origin)
	if err != nil {
		return Start{}, err
	}
	// The origin may still have the name from before a rename.
	s := Start{Repo: repo.FullName, Base: repo.DefaultBranch}
	open, err := opts.GitHub.OpenPulls(ctx, s.Repo, UpdatePrefix, ProvisionPrefix, AdoptPrefix, DiscoverPrefix, ForgetPrefix)
	if err != nil {
		return s, err
	}
	if len(open) > 0 {
		s.Open = open[0]
		return s, nil
	}
	s.Head, err = gitx.NewWriter(opts.Git).Fetch(ctx, dir, s.Base)
	return s, err
}

// Open pushes c's files as one commit on a new branch and opens a pull
// request from it.
func Open(ctx context.Context, opts Options, c Change) (Pull, error) {
	w := gitx.NewWriter(opts.Git)
	taken, err := w.RemoteBranches(ctx, c.Dir, c.Branch)
	if err != nil {
		return Pull{}, err
	}
	pr := ghx.PullRequest{Head: freeBranch(c.Branch, opts.Now(), taken), Base: c.Base, Title: c.Title, Body: c.Body}
	pull := Pull{Name: c.Name, Repo: c.Repo, Base: c.Base, Workflow: c.Workflow, LeaveOpen: c.LeaveOpen}
	if pull.Commit, err = w.CommitFiles(ctx, c.Dir, c.Head, c.Files, pr.Title); err != nil {
		return Pull{}, err
	}
	if err := w.PushNew(ctx, c.Dir, pull.Commit, pr.Head); err != nil {
		return Pull{}, fmt.Errorf("push %s: %w", pr.Head, err)
	}
	if pull.URL, err = opts.GitHub.OpenPullRequest(ctx, c.Repo, pr); err != nil {
		return Pull{}, fmt.Errorf("pushed %s, but its pull request could not be opened: %w; open it at https://github.com/%s/compare/%s...%s?expand=1",
			pr.Head, err, c.Repo, pr.Base, pr.Head)
	}
	return pull, nil
}

func freeBranch(prefix string, now time.Time, taken []string) string {
	used := map[string]bool{}
	for _, b := range taken {
		used[b] = true
	}
	for n := 1; ; n++ {
		if b := BranchName(prefix, now, n); !used[b] {
			return b
		}
	}
}

// BranchName is the nth branch of a day.
func BranchName(prefix string, now time.Time, n int) string {
	return fmt.Sprintf("%s%s-%d", prefix, now.Format("2006-01-02"), n)
}

// Merge lets GitHub merge each pull request once its required checks pass,
// except those to leave open, and calls report as soon as each is decided. One
// that changes settings must first have a Terraform plan without changes; Merge
// waits for those plans.
func Merge(ctx context.Context, opts Options, pulls []Pull, report func(Outcome) error) error {
	deadline := opts.Now().Add(planPatience)
	var waiting []Pull
	failures := map[string]int{}
	for _, p := range pulls {
		out := Outcome{Pull: p, Reason: p.LeaveOpen}
		switch {
		case p.LeaveOpen != "":
		case p.Workflow != "":
			waiting = append(waiting, p)
			continue
		default:
			out = mergeOne(ctx, opts, out)
		}
		if err := report(out); err != nil {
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
