package cli

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/gotofritz/fripouille/internal/ghx"
	"github.com/gotofritz/fripouille/internal/hcp"
	"github.com/gotofritz/fripouille/internal/instance"
	"github.com/gotofritz/fripouille/internal/pulls"
	"github.com/gotofritz/fripouille/internal/setup"
	"github.com/gotofritz/fripouille/internal/strand"
)

// setupAsker asks the user what frip setup has to know.
type setupAsker interface {
	confirmer
	// Pick has the user choose one of names.
	Pick(question string, names []string) (string, error)
	// Choose has the user tick which of rows to set up; others are shown only.
	// It returns nil when the user breaks off.
	Choose(rows []row, others []string) ([]bool, error)
}

func newTerminalSetupAsker(in io.Reader, out io.Writer) setupAsker {
	return &terminalConfirmer{in: bufio.NewScanner(in), out: out}
}

// Pick shows a numbered list and takes a number or a name; the end of input
// is an error.
func (c *terminalConfirmer) Pick(question string, names []string) (string, error) {
	list := question + "\n"
	for i, n := range names {
		list += fmt.Sprintf("  %d) %s\n", i+1, n)
	}
	for {
		if _, err := fmt.Fprintf(c.out, "%s[1-%d] ", list, len(names)); err != nil {
			return "", err
		}
		if !c.in.Scan() {
			return "", errors.Join(errors.New("nothing chosen"), c.in.Err())
		}
		answer := strings.TrimSpace(c.in.Text())
		if n, err := strconv.Atoi(answer); err == nil && n >= 1 && n <= len(names) {
			return names[n-1], nil
		}
		if slices.Contains(names, answer) {
			return answer, nil
		}
	}
}

// setupDeps are what setup takes from its surroundings.
type setupDeps struct {
	asker    func(in io.Reader, out io.Writer) setupAsker
	terminal func(in io.Reader, errOut io.Writer) bool
	getwd    func() (string, error)
	now      func() time.Time
	hcp      func() (setup.HCP, error)
	open     func(ctx context.Context, url string)
	github   func() pulls.GitHub
	sleep    func(ctx context.Context, d time.Duration) error
}

// secretAsker is gh's writer, asking on the command's own terminal.
type secretAsker struct {
	*ghx.Writer
	in  io.Reader
	out io.Writer
}

func (a secretAsker) AskSecret(ctx context.Context, repo, name string) error {
	return a.Writer.AskSecret(ctx, repo, name, a.in, a.out)
}

func newSetupCmd(deps setupDeps) *cobra.Command {
	var component, org, workspace string
	var renew, yes, pr, all bool
	cmd := &cobra.Command{
		Use:   "setup [<strand> [<unit>]]",
		Short: "Give this repository the units it is missing, on a new branch",
		Long: "Setup adds the units that this repository is missing, and a first version of the\n" +
			"files that are its own, on a new branch frip/setup. With a strand, such as make,\n" +
			"it adds only the units of that one, on the branch frip/setup-<strand>, and with a\n" +
			"unit, such as github pr-title, only that.\n" +
			"Your checked-out branch, index and files are not changed, and nothing is pushed.\n" +
			"It does not update the units that are there: frip update does.\n\n" +
			"frip setup github also sees to what the settings need outside the repository:\n" +
			"a workspace in HCP Terraform, and Actions variables and secrets on GitHub.\n" +
			"Without a strand, setup leaves the settings out and says so.\n\n" +
			"With --pr it starts from the default branch on GitHub instead, makes no local\n" +
			"branch, and opens a pull request. GitHub merges it once its required checks pass\n" +
			"if it only adds shared files; else it stays open for you. Outside a repository, or\n" +
			"with --all, it covers every one. Outside one, it first lists them for you to choose\n" +
			"from; --all skips the list.\n\n" +
			"For make and tooling it covers every component of a repository, whatever folder you\n" +
			"are in; --component does only one. A component gets a first Makefile if there is\n" +
			"a shared include for its code, or if --component names it.\n\n" +
			"frip setup tooling also puts a block of shared lines in .gitignore and\n" +
			".pre-commit-config.yaml. It changes none of the lines that are there.\n\n" +
			"frip setup docs starts a README.md, a user guide and a developer guide where there\n" +
			"are none, for you to write. It never replaces a licence.\n\n" +
			"It shows everything first and asks once. What is there already is left alone, so\n" +
			"it can be run again.",
		Example: "  frip setup\n  frip setup --pr\n  frip setup make\n  frip setup make --component ui\n  frip setup make --pr\n  frip setup github\n  frip setup github --renew\n  frip setup github --pr\n  frip setup github pr-title --pr\n  frip setup agents --pr\n  frip setup docs --pr\n  frip setup tooling --pr",
		Args:    cobra.MaximumNArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			var s strand.Strand // nil is every one
			unit := ""
			if len(args) > 0 {
				var err error
				if s, err = findStrand(args[0]); err != nil {
					return err
				}
			}
			if len(args) == 2 {
				unit = args[1]
			}
			if err := settingsFlags(cmd, s, unit); err != nil {
				return err
			}
			if all && !pr {
				return errors.New("--all needs --pr")
			}
			env, err := loadEnv()
			if err != nil {
				return err
			}
			cwd, err := deps.getwd()
			if err != nil {
				return fmt.Errorf("working folder: %w", err)
			}
			opts := setup.Options{
				Cwd: cwd, Component: component, Strand: s, Unit: unit,
				Config: env.cfg, Git: env.store.Git(), Store: env.store,
				Outside: setup.Outside{
					GitHub: ghx.NewRunner(),
					Writer: secretAsker{ghx.NewWriter(ghx.NewRunner()), cmd.InOrStdin(), cmd.ErrOrStderr()},
					HCP:    deps.hcp, Org: org, Workspace: workspace, Renew: renew, Now: deps.now,
					Open: func(url string) { deps.open(cmd.Context(), url) },
				},
			}
			var ask setupAsker
			if deps.terminal(cmd.InOrStdin(), cmd.ErrOrStderr()) {
				ask = deps.asker(cmd.InOrStdin(), cmd.ErrOrStderr())
				opts.Outside.Pick = ask.Pick
			}
			if !pr {
				plan, err := setup.Make(cmd.Context(), opts)
				if err != nil {
					return err
				}
				return carryOut(cmd, []setup.Plan{plan}, ask, yes, false, nil)
			}
			opts.Pulls = &pulls.Options{Git: opts.Git, GitHub: deps.github(), Now: deps.now, Sleep: deps.sleep}
			if _, inside := instance.Find(cwd); !all && inside {
				plan, err := setup.Make(cmd.Context(), opts)
				if err != nil {
					return err
				}
				return setupPulls(cmd, opts, []setup.Plan{plan}, ask, yes, false)
			}
			for _, name := range []string{"org", "workspace", "renew"} {
				if cmd.Flags().Changed(name) {
					return fmt.Errorf("--%s is for one repository: run it there, without --all", name)
				}
			}
			return setupEverywhere(cmd, opts, env, ask, yes, all)
		},
	}
	cmd.Flags().StringVar(&component, "component", "", "path in the repository of the only component to set up, for make and tooling (default: all of them)")
	cmd.Flags().BoolVar(&pr, "pr", false, "open a pull request on GitHub, and merge it when its checks pass if there is nothing for you to look at")
	cmd.Flags().BoolVar(&all, "all", false, "set up every repository under the root without choosing from a list, with --pr")
	cmd.Flags().BoolVar(&yes, "yes", false, "go ahead without asking")
	cmd.Flags().StringVar(&org, "org", "", "github: the HCP Terraform organization (default: your only one)")
	cmd.Flags().StringVar(&workspace, "workspace", "", "github: the HCP Terraform workspace (default: <repository>-workspace)")
	cmd.Flags().BoolVar(&renew, "renew", false, "github: replace both tokens")
	return cmd
}

// settingsFlags refuses the flags for the settings with a strand or unit that
// needs nothing outside the repository.
func settingsFlags(cmd *cobra.Command, s strand.Strand, unit string) error {
	command := "frip setup github"
	n, ok := s.(strand.Needer)
	if ok && unit != "" {
		_, ok = n.Needs(unit)
		command += " settings"
	}
	for _, name := range []string{"org", "workspace", "renew"} {
		if !ok && cmd.Flags().Changed(name) {
			return fmt.Errorf("--%s is for %s", name, command)
		}
	}
	return nil
}

// setupEverywhere sets up every instance under the root, or those the user
// chooses among them unless yes or all.
func setupEverywhere(cmd *cobra.Command, opts setup.Options, env environment, ask setupAsker, yes, all bool) error {
	h, err := env.store.Hub()
	if err != nil {
		return err
	}
	if opts.Root, err = pickRoot("", h); err != nil {
		return err
	}
	if opts.Root == "." {
		opts.Root = opts.Cwd
	}
	plans, err := setup.MakeAll(cmd.Context(), opts)
	if err != nil {
		return err
	}
	home, _ := os.UserHomeDir() //nolint:errcheck // without a home, paths are shown as they are
	if _, err := fmt.Fprintf(cmd.OutOrStdout(), "scope: every instance under %s\n", tidy(opts.Root, home)); err != nil {
		return err
	}
	if ask != nil && !yes && !all && slices.ContainsFunc(plans, func(p setup.Plan) bool { return len(p.Steps) > 0 }) {
		chosen, err := choose(ask, plans)
		if err != nil {
			return err
		}
		if !slices.ContainsFunc(chosen, func(p setup.Plan) bool { return len(p.Steps) > 0 }) {
			if _, err := fmt.Fprintln(cmd.ErrOrStderr(), "nothing chosen, nothing changed"); err != nil {
				return err
			}
		}
		return setupPulls(cmd, opts, chosen, ask, yes, true)
	}
	var show []setup.Plan
	for _, p := range plans {
		if len(p.Steps)+len(p.Notes)+len(p.Leave) > 0 || p.Skipped != "" || p.Err != nil {
			show = append(show, p)
		}
	}
	if rest := len(plans) - len(show); rest > 0 {
		if _, err := fmt.Fprintf(cmd.OutOrStdout(), "nothing to add in %d of %d\n", rest, len(plans)); err != nil {
			return err
		}
	}
	return setupPulls(cmd, opts, show, ask, yes, true)
}

// choose returns the plans for the repositories the user ticks, those to record
// the others as not needing the units, and any with an error or with work left
// to the user.
func choose(ask setupAsker, plans []setup.Plan) ([]setup.Plan, error) {
	var ready, chosen []setup.Plan
	var rows []row
	var others []string
	for _, p := range plans {
		if len(p.Steps) > 0 {
			r := row{name: p.Subject, ticked: p.Brief, unticked: "left alone: it lacks no unit"}
			if without, ok := p.DoWithout(); ok {
				r.unticked = without.Brief
			}
			ready, rows = append(ready, p), append(rows, r)
			continue
		}
		others = append(others, "          "+headline(p))
		if p.Err != nil || len(p.Leave) > 0 {
			chosen = append(chosen, p)
		}
	}
	ticks, err := ask.Choose(rows, others)
	for i, ticked := range ticks {
		if ticked {
			chosen = append(chosen, ready[i])
		} else if without, ok := ready[i].DoWithout(); ok {
			chosen = append(chosen, without)
		}
	}
	return chosen, err
}

// setupPulls carries out plans and lets GitHub merge the pull requests that
// may merge by themselves.
func setupPulls(cmd *cobra.Command, opts setup.Options, plans []setup.Plan, ask setupAsker, yes, everywhere bool) error {
	report := &pullReport{out: cmd.ErrOrStderr(), opts: *opts.Pulls}
	err := carryOut(cmd, plans, ask, yes, everywhere, report)
	return errors.Join(report.finish(cmd.Context()), err)
}

// carryOut shows plans, asks once (ask is nil without a terminal), and applies
// them. With everywhere, one that fails does not stop the others. report takes
// the pull requests; nil when the plans open none.
func carryOut(cmd *cobra.Command, plans []setup.Plan, ask setupAsker, yes, everywhere bool, report *pullReport) error {
	var ready []setup.Plan
	var repos, without, failed []string
	for _, p := range plans {
		if err := renderSetup(cmd.OutOrStdout(), p); err != nil {
			return err
		}
		if p.Err != nil {
			failed = append(failed, p.Subject)
		}
		if len(p.Steps) > 0 {
			ready = append(ready, p)
			if p.NotNeeded {
				without = append(without, p.Subject)
			} else {
				repos = append(repos, p.Subject)
			}
		}
	}
	if len(ready) > 0 {
		question := "Go ahead? [y/N] "
		if everywhere {
			question = pullsQuestion(repos, without)
		}
		if ok, err := agreed(cmd, ready, ask, yes, question); err != nil {
			return err
		} else if !ok {
			ready = nil
		}
	}
	for _, p := range ready {
		prefix := ""
		if everywhere {
			prefix = p.Subject + ": "
		}
		var unsaid error
		say := func(msg string) {
			_, err := fmt.Fprintln(cmd.ErrOrStderr(), prefix+msg)
			unsaid = errors.Join(unsaid, err)
		}
		pull, err := setup.Apply(cmd.Context(), p, say)
		if pull != nil {
			unsaid = errors.Join(unsaid, report.opened(cmd.Context(), *pull))
		}
		if err != nil && everywhere {
			say("failed: " + err.Error())
			failed = append(failed, p.Subject)
			err = nil
		}
		if err := errors.Join(err, unsaid); err != nil {
			return err
		}
	}
	if len(failed) > 0 {
		return fmt.Errorf("not set up: %s", strings.Join(failed, ", "))
	}
	return nil
}

// pullsQuestion names the repositories that get units, and those recorded as
// doing without them.
func pullsQuestion(repos, without []string) string {
	records := "that records what is not needed in " + strings.Join(without, ", ")
	switch {
	case len(without) == 0:
		return fmt.Sprintf("Open a pull request in %s? [y/N] ", strings.Join(repos, ", "))
	case len(repos) == 0:
		return fmt.Sprintf("Open a pull request %s? [y/N] ", records)
	default:
		return fmt.Sprintf("Open a pull request in %s, and one %s? [y/N] ", strings.Join(repos, ", "), records)
	}
}

// agreed asks whether to go ahead with plans, if there is anyone to ask.
func agreed(cmd *cobra.Command, plans []setup.Plan, ask setupAsker, yes bool, question string) (bool, error) {
	switch {
	case ask == nil && !yes:
		_, err := fmt.Fprintln(cmd.ErrOrStderr(), "plan only, nothing changed: run on a terminal to go ahead, or with --yes")
		return false, err
	case ask == nil && slices.ContainsFunc(plans, func(p setup.Plan) bool { return p.Asks }):
		return false, errors.New("you have to enter a GitHub token: run this on a terminal")
	case yes:
		return true, nil
	}
	return ask.Confirm(question)
}

// renderSetup shows the plan: what frip will do, what it leaves to the user
// and what it left alone.
func renderSetup(w io.Writer, p setup.Plan) error {
	var b strings.Builder
	b.WriteString(headline(p) + "\n")
	for _, s := range p.Steps {
		fmt.Fprintf(&b, "  %s\n", s.Text)
		for _, d := range s.Details {
			fmt.Fprintf(&b, "    %s\n", d)
		}
	}
	for _, n := range p.Notes {
		fmt.Fprintf(&b, "note: %s\n", n)
	}
	for _, m := range p.Leave {
		fmt.Fprintf(&b, "\n%s\n\n%s\n", m.Title, m.Text)
	}
	_, err := io.WriteString(w, b.String())
	return err
}

// headline is the first line about p.
func headline(p setup.Plan) string {
	switch {
	case p.Err != nil:
		return fmt.Sprintf("%s: failed: %v", p.Subject, p.Err)
	case p.Skipped != "":
		return fmt.Sprintf("%s: skipped: %s", p.Subject, p.Skipped)
	case len(p.Steps) == 0:
		return p.Subject + ": nothing to add"
	default:
		return p.Subject + ": this will"
	}
}

// loginToHCP uses the login terraform login saved.
func loginToHCP() (setup.HCP, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("find the HCP Terraform login: %w", err)
	}
	token, err := hcp.Login(os.Getenv, home)
	if err != nil {
		return nil, err
	}
	return hcp.New(hcp.Address, token), nil
}

// browserCommand is what opens url in the browser on an operating system.
func browserCommand(goos, url string) []string {
	switch goos {
	case "darwin":
		return []string{"open", url}
	case "windows":
		return []string{"rundll32", "url.dll,FileProtocolHandler", url}
	default:
		return []string{"xdg-open", url}
	}
}

// openBrowser shows url in the browser. Failing is fine: the user has the
// link too.
func openBrowser(goos string) func(ctx context.Context, url string) {
	return func(ctx context.Context, url string) {
		args := browserCommand(goos, url)
		cmd := exec.CommandContext(ctx, args[0], args[1:]...) //nolint:gosec // a fixed program, and a link frip made
		if cmd.Start() == nil {
			go cmd.Wait() //nolint:errcheck // nothing to do about it
		}
	}
}
