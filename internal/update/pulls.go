package update

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/gotofritz/fripouille/internal/pulls"
	"github.com/gotofritz/fripouille/internal/strand"
)

// startOnGitHub sets what ip starts from. It leaves ip.Head empty when there
// is nothing to plan.
func startOnGitHub(ctx context.Context, opts Options, ip *InstancePlan) error {
	start, err := pulls.Find(ctx, *opts.Pulls, ip.Dir)
	if errors.Is(err, pulls.ErrNoOrigin) {
		ip.Warnings = append(ip.Warnings, "skipping "+ip.Name+": "+err.Error())
		return nil
	}
	ip.Repo, ip.Base, ip.Head, ip.OpenPull = start.Repo, start.Base, start.Head, start.Open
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

// Open opens the pull request of ip, a plan made with opts.Pulls.
func Open(ctx context.Context, opts Options, ip InstancePlan) (pulls.Pull, error) {
	return pulls.Open(ctx, *opts.Pulls, pulls.Change{
		Start: pulls.Start{Repo: ip.Repo, Base: ip.Base, Head: ip.Head},
		Name:  ip.Name, Dir: ip.Dir, Files: ip.Files, Branch: pulls.UpdatePrefix,
		Title: commitMessage(ip), Body: description(ip), Workflow: ip.Workflow,
	})
}

func description(ip InstancePlan) string {
	var updated, left strings.Builder
	for _, u := range ip.Units {
		line := fmt.Sprintf("- `%s` %d to %d", u.Key, u.From, u.To)
		if u.Computed {
			line = fmt.Sprintf("- `%s`, worked out again", u.Key)
		}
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
