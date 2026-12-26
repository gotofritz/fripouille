package cli

import (
	"context"
	"fmt"
	"io"
	"time"

	"github.com/gotofritz/fripouille/internal/ghx"
	"github.com/gotofritz/fripouille/internal/pulls"
)

// sleep waits for d, or until ctx is cancelled.
func sleep(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-t.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// gitHub is GitHub through the user's gh.
type gitHub struct {
	*ghx.Runner
	*ghx.Writer
}

func newGitHub() pulls.GitHub {
	r := ghx.NewRunner()
	return gitHub{r, ghx.NewWriter(r)}
}

// pullReport lets GitHub merge the pull requests frip opened, and says what
// becomes of each.
type pullReport struct {
	out  io.Writer
	opts pulls.Options
	// waiting are those whose Terraform plan decides.
	waiting []pulls.Pull
}

// opened says what becomes of p, under the line with its address.
func (r *pullReport) opened(ctx context.Context, p pulls.Pull) error {
	if p.Workflow != "" && p.LeaveOpen == "" {
		r.waiting = append(r.waiting, p)
		_, err := fmt.Fprintln(r.out, "    waits for its Terraform plan")
		return err
	}
	return r.decide(ctx, "    ", p)
}

// finish reports the ones that waited, which it does for all at once.
func (r *pullReport) finish(ctx context.Context) error {
	if len(r.waiting) == 0 {
		return nil
	}
	if _, err := fmt.Fprintln(r.out, "waiting for the Terraform plans, for up to five minutes"); err != nil {
		return err
	}
	return r.decide(ctx, "", r.waiting...)
}

// decide reports on each of ps: under its address when there is an indent,
// else by name.
func (r *pullReport) decide(ctx context.Context, indent string, ps ...pulls.Pull) error {
	return pulls.Merge(ctx, r.opts, ps, func(o pulls.Outcome) error {
		msg := "✅ merges when its checks pass"
		if !o.Merges {
			msg = "left open: " + o.Reason
			if o.PlanURL != "" {
				msg += "\n    plan: " + o.PlanURL
			}
		}
		if indent == "" {
			msg = o.Pull.Name + ": " + msg
		}
		_, err := fmt.Fprintln(r.out, indent+msg)
		return err
	})
}
