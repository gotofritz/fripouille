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

// mergePulls lets GitHub merge the pull requests frip opened, and says what
// becomes of each.
func mergePulls(ctx context.Context, out io.Writer, opts pulls.Options, opened []pulls.Pull) error {
	for _, p := range opened {
		if p.Workflow != "" && p.LeaveOpen == "" {
			if _, err := fmt.Fprintln(out, "waiting for the Terraform plans, for up to five minutes"); err != nil {
				return err
			}
			break
		}
	}
	return pulls.Merge(ctx, opts, opened, func(o pulls.Outcome) error {
		msg := "merges when its checks pass"
		if !o.Merges {
			msg = "left open: " + o.Reason
			if o.PlanURL != "" {
				msg += "\n  plan: " + o.PlanURL
			}
		}
		_, err := fmt.Fprintf(out, "%s: %s\n", o.Pull.Name, msg)
		return err
	})
}
