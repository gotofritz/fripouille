package cli

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/gotofritz/fripouille/internal/ghx"
	"github.com/gotofritz/fripouille/internal/gitx"
	"github.com/gotofritz/fripouille/internal/update"
)

// confirmer asks a yes/no question.
type confirmer interface {
	Confirm(question string) (bool, error)
}

type terminalConfirmer struct {
	in  *bufio.Scanner
	out io.Writer
}

func newTerminalConfirmer(in io.Reader, out io.Writer) confirmer {
	return &terminalConfirmer{in: bufio.NewScanner(in), out: out}
}

// Confirm takes y or yes; an empty answer or end of input is no, and
// anything else is asked again.
func (c *terminalConfirmer) Confirm(question string) (bool, error) {
	for {
		if _, err := fmt.Fprint(c.out, question); err != nil {
			return false, err
		}
		if !c.in.Scan() {
			return false, c.in.Err()
		}
		switch strings.ToLower(strings.TrimSpace(c.in.Text())) {
		case "y", "yes":
			return true, nil
		case "", "n", "no":
			return false, nil
		}
	}
}

// updateDeps are what update takes from its surroundings, so tests can
// script the review.
type updateDeps struct {
	confirmer func(in io.Reader, out io.Writer) confirmer
	terminal  func(in io.Reader, errOut io.Writer) bool
	getwd     func() (string, error)
	now       func() time.Time
	github    func() update.GitHub
	sleep     func(ctx context.Context, d time.Duration) error
}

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

func newGitHub() update.GitHub {
	r := ghx.NewRunner()
	return gitHub{r, ghx.NewWriter(r)}
}

func newUpdateCmd(deps updateDeps) *cobra.Command {
	var here, all, yes, pr bool
	cmd := &cobra.Command{
		Use:   "update",
		Short: "Bring repositories to the latest unit versions, on a new branch",
		Long: "Update merges each managed unit that is behind the store's latest version\n" +
			"into the repository's committed files, and commits the result on a new\n" +
			"branch frip/update-<date>-<n>. Your checked-out branch, index and files are\n" +
			"not changed, and nothing is pushed. Inside an instance it updates that one,\n" +
			"elsewhere every instance under the root.\n\n" +
			"With --pr it starts from each repository's default branch on GitHub instead,\n" +
			"makes no local branch, and opens a pull request that GitHub merges once its\n" +
			"required checks pass. One that changes the GitHub settings merges only when\n" +
			"its Terraform plan shows no changes. It needs gh, signed in.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if here && all {
				return errors.New("--here and --all cannot be combined")
			}
			su, err := loadEnv()
			if err != nil {
				return err
			}
			h, err := su.store.Hub()
			if err != nil {
				return err
			}
			cwd, err := deps.getwd()
			if err != nil {
				return fmt.Errorf("working folder: %w", err)
			}
			root, err := pickRoot("", h)
			if err != nil {
				return err
			}
			if root == "." {
				root = cwd
			}
			opts := update.Options{
				Cwd: cwd, Here: here, All: all, Root: root,
				Config: su.cfg, Git: gitx.NewRunner(), Store: su.store, Now: deps.now,
				Pulls: pr, GitHub: deps.github(), Sleep: deps.sleep,
			}
			plan, err := update.Make(cmd.Context(), opts)
			if err != nil {
				return err
			}
			out := cmd.OutOrStdout()
			if err := renderScope(out, plan, root); err != nil {
				return err
			}
			var ask confirmer
			if !yes && deps.terminal(cmd.InOrStdin(), cmd.ErrOrStderr()) {
				ask = deps.confirmer(cmd.InOrStdin(), cmd.ErrOrStderr())
			}
			if pr {
				return updatePulls(cmd, opts, plan, ask, yes)
			}
			planOnly := false
			for _, ip := range plan.Instances {
				if err := renderPlan(cmd, opts.Git, ip); err != nil {
					return err
				}
				if len(ip.Files) == 0 {
					continue
				}
				switch {
				case yes:
				case ask != nil:
					ok, err := ask.Confirm(fmt.Sprintf("Create the update branch in %s? [y/N] ", ip.Name))
					if err != nil {
						return err
					}
					if !ok {
						continue
					}
				default:
					planOnly = true
					continue
				}
				res, err := update.Apply(cmd.Context(), opts, ip)
				if err != nil {
					return fmt.Errorf("%s: %w", ip.Name, err)
				}
				msg := fmt.Sprintf("%s: created branch %s", ip.Name, res.Branch)
				if res.Worktree != "" {
					msg += ", checked out at " + res.Worktree
				}
				if _, err := fmt.Fprintln(out, msg); err != nil {
					return err
				}
			}
			if planOnly {
				return sayPlanOnly(cmd)
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&here, "here", false, "update only the instance holding the current folder")
	cmd.Flags().BoolVar(&all, "all", false, "update every instance under the root")
	cmd.Flags().BoolVar(&yes, "yes", false, "create the branches without asking")
	cmd.Flags().BoolVar(&pr, "pr", false, "open a pull request on GitHub for each update, and merge it when its checks pass")
	return cmd
}

func sayPlanOnly(cmd *cobra.Command) error {
	_, err := fmt.Fprintln(cmd.ErrOrStderr(), "plan only, nothing written: run on a terminal to review, or with --yes")
	return err
}

// updatePulls shows every plan, asks once (ask is nil without a terminal),
// then opens the pull requests and lets GitHub merge them.
func updatePulls(cmd *cobra.Command, opts update.Options, plan update.Plan, ask confirmer, yes bool) error {
	out := cmd.OutOrStdout()
	var ready []update.InstancePlan
	var repos, failed []string
	for _, ip := range plan.Instances {
		if err := renderPlan(cmd, opts.Git, ip); err != nil {
			return err
		}
		if ip.Err != nil {
			failed = append(failed, ip.Name)
		}
		if len(ip.Files) > 0 {
			ready = append(ready, ip)
			repos = append(repos, ip.Repo)
		}
	}
	if len(ready) > 0 && !yes {
		if ask == nil {
			ready = nil
			if err := sayPlanOnly(cmd); err != nil {
				return err
			}
		} else {
			ok, err := ask.Confirm(fmt.Sprintf("\nOpen a pull request in %s? They merge by themselves when their checks pass. [y/N] ", strings.Join(repos, ", ")))
			if err != nil {
				return err
			}
			if !ok {
				ready = nil
			}
		}
	}
	var pulls []update.Pull
	for _, ip := range ready {
		pull, err := update.Open(cmd.Context(), opts, ip)
		msg := "opened " + pull.URL
		if err != nil {
			failed = append(failed, ip.Name)
			msg = "failed: " + err.Error()
		} else {
			pulls = append(pulls, pull)
		}
		if _, err := fmt.Fprintf(out, "%s: %s\n", ip.Name, msg); err != nil {
			return err
		}
	}
	for _, p := range pulls {
		if p.Workflow != "" {
			if _, err := fmt.Fprintln(out, "waiting for the Terraform plans, for up to five minutes"); err != nil {
				return err
			}
			break
		}
	}
	err := update.Merge(cmd.Context(), opts, pulls, func(o update.Outcome) error {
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
	if err != nil {
		return err
	}
	if len(failed) > 0 {
		return fmt.Errorf("not updated: %s", strings.Join(failed, ", "))
	}
	return nil
}

func renderScope(w io.Writer, plan update.Plan, root string) error {
	names := make([]string, 0, len(plan.Instances))
	for _, ip := range plan.Instances {
		names = append(names, ip.Name)
	}
	var err error
	if plan.All {
		home, _ := os.UserHomeDir() //nolint:errcheck // without a home, paths are shown as they are
		_, err = fmt.Fprintf(w, "scope: every instance under %s: %s\n", tidy(root, home), strings.Join(names, ", "))
	} else {
		_, err = fmt.Fprintf(w, "scope: %s\n", strings.Join(names, ", "))
	}
	return err
}

func renderPlan(cmd *cobra.Command, git *gitx.Runner, ip update.InstancePlan) error {
	var b strings.Builder
	b.WriteString("\n")
	switch {
	case ip.Err != nil:
		fmt.Fprintf(&b, "%s: failed: %v\n", ip.Name, ip.Err)
	case ip.OpenPull != "":
		fmt.Fprintf(&b, "%s: skipped, its last update is still open: %s\n", ip.Name, ip.OpenPull)
	case len(ip.Units) == 0 && len(ip.Files) == 0:
		fmt.Fprintf(&b, "%s: nothing to update\n", ip.Name)
	}
	for _, u := range ip.Units {
		state := "merged"
		if len(u.Conflicts) > 0 {
			state = "conflict, left at its version"
		}
		fmt.Fprintf(&b, "%s/%s: %s %d -> %d: %s\n", ip.Name, u.Component, u.Key, u.From, u.To, state)
		for _, c := range u.Conflicts {
			where := c.Path
			for _, l := range c.Lines {
				where += fmt.Sprintf(" line %d-%d", l.Start, l.End)
			}
			fmt.Fprintf(&b, "  conflict: %s: %s\n", where, c.Reason)
		}
	}
	for _, p := range ip.Uncommitted {
		fmt.Fprintf(&b, "  %s has uncommitted changes, not included\n", p)
	}
	for _, warning := range ip.Warnings {
		fmt.Fprintf(&b, "  warning: %s\n", warning)
	}
	for _, p := range sortedPaths(ip.Files) {
		d, err := git.Diff(cmd.Context(), p, ip.Old[p], ip.Files[p])
		if err != nil {
			return err
		}
		b.WriteString(d)
	}
	_, err := io.WriteString(cmd.OutOrStdout(), b.String())
	return err
}

func sortedPaths(m map[string][]byte) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
