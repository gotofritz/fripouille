package update

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/gotofritz/fripouille/internal/add"
	"github.com/gotofritz/fripouille/internal/instance"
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
	return pulls.Open(ctx, *opts.Pulls, change(ip))
}

// change is the one commit of ip.
func change(ip InstancePlan) pulls.Change {
	return pulls.Change{
		Start: pulls.Start{Repo: ip.Repo, Base: ip.Base, Head: ip.Head},
		Name:  ip.Name, Dir: ip.Dir, Files: ip.Files, Branch: pulls.UpdatePrefix,
		Title: subject(ip), Body: description(ip), Workflow: ip.Workflow, LeaveOpen: ip.LeaveOpen(),
	}
}

// LeaveOpen is why ip's pull request is for the user to merge, "" when it may
// merge by itself.
func (ip InstancePlan) LeaveOpen() string { return ip.Added.LeaveOpen() }

func description(ip InstancePlan) string {
	var does, left strings.Builder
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
			does.WriteString(line + "\n")
		}
	}
	for _, l := range ip.Added.Lines() {
		does.WriteString("- " + l + "\n")
	}
	if len(ip.Without) > 0 {
		names := make([]string, 0, len(ip.Without))
		for _, w := range ip.Without {
			names = append(names, w.Key+inComponent(w.Component))
		}
		fmt.Fprintf(&does, "- records %s as not needed in `%s`, so frip stops offering it: delete the entry to change your mind\n", add.And(names), instance.FileName)
	}
	body := "From `frip update`:\n\n" + does.String()
	if left.Len() > 0 {
		body += "\nLeft out, because they conflict with changes made here:\n\n" + left.String()
	}
	body += ip.Added.Left()
	if ip.Workflow != "" {
		body += "\nMerging this applies the repository's settings on GitHub. If the Terraform plan shows changes, read it before you merge.\n"
	}
	return body
}
