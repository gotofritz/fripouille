package cli

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/gotofritz/fripouille/internal/add"
	"github.com/gotofritz/fripouille/internal/gitx"
	"github.com/gotofritz/fripouille/internal/instance"
	"github.com/gotofritz/fripouille/internal/pulls"
	"github.com/gotofritz/fripouille/internal/scan"
	"github.com/gotofritz/fripouille/internal/update"
)

// confirmer asks a yes/no question, and which rows of a list to keep.
type confirmer interface {
	Confirm(question string) (bool, error)
	Tick(groups []group, ticks []bool, first, last string) ([]bool, error)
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
	github    func() pulls.GitHub
	sleep     func(ctx context.Context, d time.Duration) error
}

func newUpdateCmd(deps updateDeps) *cobra.Command {
	var here, all, yes, pr bool
	var component string
	cmd := &cobra.Command{
		Use:   "update [<strand> [<unit>]]",
		Short: "Bring repositories to the latest units and add what they lack, on a new branch",
		Long: "Update merges each managed unit that is behind the store's latest version\n" +
			"into the repository's committed files, adds the units that frip status lists as\n" +
			"missing, with a first version of the files they need, and commits all of it on a\n" +
			"new branch frip/update-<date>-<n>. Your checked-out branch, index and files are\n" +
			"not changed, and nothing is pushed. Inside an instance it updates that one,\n" +
			"elsewhere every instance under the root.\n\n" +
			"A strand, or a strand and a unit, limits it to those, and --component to one\n" +
			"component.\n\n" +
			"On a terminal it first lists what it would add. Untick what a repository can do\n" +
			"without: that goes under not_needed in its .fripouille.yml, and frip does not offer\n" +
			"it again. With --yes it asks nothing, and adds all that is missing and not declared\n" +
			"there.\n\n" +
			"With --pr it starts from each repository's default branch on GitHub instead,\n" +
			"makes no local branch, and opens a pull request that GitHub merges once its\n" +
			"required checks pass. It leaves one open that adds more than shared files, such as\n" +
			"a first Makefile. One that changes the GitHub settings merges only when\n" +
			"its Terraform plan shows no changes. It needs gh, signed in.\n\n" +
			"It does not add the GitHub settings: run frip provision in the repository.",
		Example: "  frip update                                 what is behind or missing\n" +
			"  frip update --pr                            the same, in pull requests\n" +
			"  frip update agents --pr                     only the units of one strand\n" +
			"  frip update github pr-title --all --pr      one unit, everywhere\n" +
			"  frip update tooling --component server      one component",
		Args: cobra.MaximumNArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			if here && all {
				return errors.New("--here and --all cannot be combined")
			}
			scope := add.Scope{Component: component}
			if len(args) > 0 {
				s, err := findStrand(args[0])
				if err != nil {
					return err
				}
				scope.Strand = s
			}
			if len(args) > 1 {
				scope.Unit = args[1]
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
				Scope: scope,
				Cwd:   cwd, Here: here, All: all, Root: root,
				Config: su.cfg, Git: gitx.NewRunner(), Store: su.store, Now: deps.now,
			}
			if pr {
				opts.Pulls = &pulls.Options{Git: opts.Git, GitHub: deps.github(), Now: deps.now, Sleep: deps.sleep}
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
			if ask != nil {
				if ok, err := choose(cmd.Context(), ask, opts, plan); err != nil || !ok {
					return errors.Join(err, sayNothingChanged(cmd, err))
				}
			}
			if pr {
				return updatePulls(cmd, opts, plan, ask, yes)
			}
			planOnly := false
			for _, ip := range plan.Instances {
				if err := renderPlan(cmd, opts, ip); err != nil {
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
			if err := sayProvision(out, plan); err != nil || !planOnly {
				return err
			}
			return sayPlanOnly(cmd)
		},
	}
	cmd.Flags().BoolVar(&here, "here", false, "update only the instance holding the current folder")
	cmd.Flags().BoolVar(&all, "all", false, "update every instance under the root")
	cmd.Flags().BoolVar(&yes, "yes", false, "ask nothing: add all that is missing, and create the branches")
	cmd.Flags().StringVar(&component, "component", "", "update only the component at this path, such as server; . is the top folder")
	cmd.Flags().BoolVar(&pr, "pr", false, "open a pull request on GitHub for each update, and merge it when its checks pass")
	return cmd
}

func sayPlanOnly(cmd *cobra.Command) error {
	_, err := fmt.Fprintln(cmd.ErrOrStderr(), "plan only, nothing written: run on a terminal to review, or with --yes")
	return err
}

// sayNothingChanged is for the end of the input, which is no error.
func sayNothingChanged(cmd *cobra.Command, err error) error {
	if err != nil {
		return nil
	}
	_, err = fmt.Fprintln(cmd.ErrOrStderr(), "\nnothing changed")
	return err
}

// sayProvision names the repositories without their settings on GitHub.
func sayProvision(w io.Writer, plan update.Plan) error {
	var names []string
	for _, ip := range plan.Instances {
		if ip.Unprovisioned {
			names = append(names, ip.Name)
		}
	}
	if len(names) == 0 {
		return nil
	}
	_, err := fmt.Fprintf(w, "\n%s is missing in %s: run frip provision there\n", add.SettingsKey, strings.Join(names, ", "))
	return err
}

// pullsQuestion asks about the pull requests of the repositories that merge by
// themselves and of those that stay open.
func pullsQuestion(merges, open []string) string {
	all := strings.Join(slices.Concat(merges, open), ", ")
	var what string
	switch {
	case len(open) == 0 && len(merges) == 1:
		what = "It merges by itself when its checks pass."
	case len(open) == 0:
		what = "They merge by themselves when their checks pass."
	case len(merges) == 0 && len(open) == 1:
		what = "It stays open for you."
	case len(merges) == 0:
		what = "They stay open for you."
	default:
		merge, stay := "merge by themselves when their checks pass", "stay"
		if len(merges) == 1 {
			merge = "merges by itself when its checks pass"
		}
		if len(open) == 1 {
			stay = "stays"
		}
		what = fmt.Sprintf("%s %s; %s %s open for you.", strings.Join(merges, ", "), merge, strings.Join(open, ", "), stay)
	}
	return fmt.Sprintf("Open a pull request in %s? %s [y/N] ", all, what)
}

// updatePulls shows every plan, asks once (ask is nil without a terminal),
// then opens the pull requests and lets GitHub merge them.
func updatePulls(cmd *cobra.Command, opts update.Options, plan update.Plan, ask confirmer, yes bool) error {
	out := cmd.OutOrStdout()
	var ready []update.InstancePlan
	var merges, open, failed []string
	for _, ip := range plan.Instances {
		if err := renderPlan(cmd, opts, ip); err != nil {
			return err
		}
		if ip.Err != nil {
			failed = append(failed, ip.Name)
		}
		if len(ip.Files) > 0 {
			ready = append(ready, ip)
			if ip.LeaveOpen() == "" {
				merges = append(merges, ip.Repo)
			} else {
				open = append(open, ip.Repo)
			}
		}
	}
	if len(ready) > 0 && !yes {
		if ask == nil {
			ready = nil
			if err := sayPlanOnly(cmd); err != nil {
				return err
			}
		} else {
			ok, err := ask.Confirm("\n" + pullsQuestion(merges, open))
			if err != nil {
				return err
			}
			if !ok {
				ready = nil
			}
		}
	}
	report := &pullReport{out: out, opts: *opts.Pulls}
	for _, ip := range ready {
		pull, err := update.Open(cmd.Context(), opts, ip)
		msg := "opened " + pull.URL
		if err != nil {
			failed = append(failed, ip.Name)
			msg = "failed: " + err.Error()
		}
		if _, err := fmt.Fprintf(out, "%s: %s\n", ip.Name, msg); err != nil {
			return err
		}
		if err == nil {
			if err := report.opened(cmd.Context(), pull); err != nil {
				return err
			}
		}
	}
	if err := errors.Join(report.finish(cmd.Context()), sayProvision(out, plan)); err != nil {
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

// renderPlan shows what happens to ip. What is new is named, and what changes
// in a file that is there is shown.
func renderPlan(cmd *cobra.Command, opts update.Options, ip update.InstancePlan) error {
	var b strings.Builder
	b.WriteString("\n")
	switch {
	case ip.Err != nil:
		fmt.Fprintf(&b, "%s: failed: %v\n", ip.Name, ip.Err)
	case ip.OpenPull != "":
		fmt.Fprintf(&b, "%s: skipped, a pull request from frip is still open: %s\n", ip.Name, ip.OpenPull)
	case len(ip.Units) == 0 && len(ip.Files) == 0:
		fmt.Fprintf(&b, "%s: nothing to update\n", ip.Name)
	}
	for _, u := range ip.Units {
		if u.Computed {
			fmt.Fprintf(&b, "%s/%s: %s: worked out again\n", ip.Name, u.Component, u.Key)
			continue
		}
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
	for _, u := range ip.Added.Units {
		if u.Version == 0 {
			fmt.Fprintf(&b, "%s/%s: %s: added\n", ip.Name, u.Component, u.Key)
			continue
		}
		fmt.Fprintf(&b, "%s/%s: %s: added, version %d\n", ip.Name, u.Component, u.Key, u.Version)
	}
	for _, i := range ip.Without {
		fmt.Fprintf(&b, "%s/%s: %s: recorded as not needed\n", ip.Name, i.Component, i.Key)
	}
	rest := ip.Added
	rest.Units = nil
	for _, l := range rest.Lines() {
		fmt.Fprintf(&b, "  %s\n", l)
	}
	for _, p := range ip.Uncommitted {
		fmt.Fprintf(&b, "  %s has uncommitted changes, not included\n", p)
	}
	for _, warning := range ip.Warnings {
		fmt.Fprintf(&b, "  warning: %s\n", warning)
	}
	for _, p := range sortedPaths(ip.Files) {
		if _, added := ip.Added.Files[p]; added && !edited(ip.Added, p) {
			continue
		}
		d, err := opts.Git.Diff(cmd.Context(), p, ip.Old[p], ip.Files[p])
		if err != nil {
			return err
		}
		b.WriteString(d)
	}
	writeLeft(&b, ip.Added.Notes, ip.Added.Leave)
	if why := ip.LeaveOpen(); why != "" && opts.Pulls != nil && len(ip.Files) > 0 {
		fmt.Fprintf(&b, "%s's pull request stays open for you: %s\n", ip.Name, why)
	}
	_, err := io.WriteString(cmd.OutOrStdout(), b.String())
	return err
}

// edited reports whether p changes a file of the repository's own that is there.
func edited(added add.Plan, p string) bool {
	return p == instance.FileName || slices.Contains(added.Blocks, p) ||
		slices.ContainsFunc(added.Again, func(r scan.Reworked) bool { return r.File == p })
}

func sortedPaths(m map[string][]byte) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
