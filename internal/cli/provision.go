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

	"github.com/gotofritz/fripouille/internal/add"
	"github.com/gotofritz/fripouille/internal/ghx"
	"github.com/gotofritz/fripouille/internal/hcp"
	"github.com/gotofritz/fripouille/internal/provision"
	"github.com/gotofritz/fripouille/internal/pulls"
)

// provisionAsker asks the user what frip provision has to know.
type provisionAsker interface {
	Confirm(question string) (bool, error)
	// Pick has the user choose one of names.
	Pick(question string, names []string) (string, error)
}

func newTerminalProvisionAsker(in io.Reader, out io.Writer) provisionAsker {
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

// provisionDeps are what provision takes from its surroundings.
type provisionDeps struct {
	asker    func(in io.Reader, out io.Writer) provisionAsker
	terminal func(in io.Reader, errOut io.Writer) bool
	getwd    func() (string, error)
	now      func() time.Time
	hcp      func() (provision.HCP, error)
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

func newProvisionCmd(deps provisionDeps) *cobra.Command {
	var org, workspace string
	var renew, yes, pr bool
	cmd := &cobra.Command{
		Use:   "provision",
		Short: "Link this repository to GitHub and HCP Terraform, once",
		Long: "Provision gives the repository you are in its settings on GitHub: the unit\n" +
			"github/settings with a first infra/main.tf and infra/imports.tf, and what those\n" +
			"need outside the repository: a workspace in HCP Terraform, and Actions variables\n" +
			"and secrets on GitHub. Each repository needs it once. Every other unit, and a\n" +
			"newer version of this one, comes with frip update.\n\n" +
			"The repository has to be on GitHub, and public, with you as an admin. It needs gh,\n" +
			"signed in, and the login of terraform login. It opens GitHub's form for a token,\n" +
			"which you paste into gh: frip never sees that one.\n\n" +
			"The files go on a new local branch frip/provision-<date>-<n>, made from the last\n" +
			"commit. Your checked-out branch, index and files are not changed, and nothing is\n" +
			"pushed. With --pr frip starts from the default branch on GitHub instead, and opens\n" +
			"a pull request. It never merges by itself: merging applies the settings.\n\n" +
			"It shows everything first and asks once. What is there already is left alone, so\n" +
			"it can be run again, also after it stopped half way.",
		Example: "  frip provision\n  frip provision --pr\n  frip provision --renew",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			env, err := loadEnv()
			if err != nil {
				return err
			}
			cwd, err := deps.getwd()
			if err != nil {
				return fmt.Errorf("working folder: %w", err)
			}
			opts := provision.Options{
				Cwd: cwd, Config: env.cfg, Git: env.store.Git(), Store: env.store,
				Outside: provision.Outside{
					GitHub: ghx.NewRunner(),
					Writer: secretAsker{ghx.NewWriter(ghx.NewRunner()), cmd.InOrStdin(), cmd.ErrOrStderr()},
					HCP:    deps.hcp, Org: org, Workspace: workspace, Renew: renew, Now: deps.now,
					Open: func(url string) { deps.open(cmd.Context(), url) },
				},
			}
			var ask provisionAsker
			if deps.terminal(cmd.InOrStdin(), cmd.ErrOrStderr()) {
				ask = deps.asker(cmd.InOrStdin(), cmd.ErrOrStderr())
				opts.Outside.Pick = ask.Pick
			}
			if pr {
				opts.Pulls = &pulls.Options{Git: opts.Git, GitHub: deps.github(), Now: deps.now, Sleep: deps.sleep}
			}
			plan, err := provision.Make(cmd.Context(), opts)
			if err != nil {
				return err
			}
			if err := renderProvision(cmd.OutOrStdout(), plan); err != nil || len(plan.Steps) == 0 {
				return err
			}
			if ok, err := agreed(cmd, plan, ask, yes); err != nil || !ok {
				return err
			}
			return carryOut(cmd, plan, opts.Pulls)
		},
	}
	cmd.Flags().BoolVar(&pr, "pr", false, "open a pull request on GitHub with the files, for you to merge, instead of making a local branch")
	cmd.Flags().BoolVar(&renew, "renew", false, "replace both tokens, such as when they expire")
	cmd.Flags().StringVar(&org, "org", "", "the HCP Terraform organization (default: your only one)")
	cmd.Flags().StringVar(&workspace, "workspace", "", "the HCP Terraform workspace (default: <repository>-workspace)")
	cmd.Flags().BoolVar(&yes, "yes", false, "go ahead without asking")
	return cmd
}

// carryOut applies plan and says what each step did.
func carryOut(cmd *cobra.Command, plan provision.Plan, opts *pulls.Options) error {
	var unsaid error
	pull, err := provision.Apply(cmd.Context(), plan, func(msg string) {
		_, err := fmt.Fprintln(cmd.ErrOrStderr(), msg)
		unsaid = errors.Join(unsaid, err)
	})
	if pull != nil {
		report := &pullReport{out: cmd.ErrOrStderr(), opts: *opts}
		unsaid = errors.Join(unsaid, report.opened(cmd.Context(), *pull))
	}
	return errors.Join(err, unsaid)
}

// agreed asks whether to go ahead with plan, if there is anyone to ask.
func agreed(cmd *cobra.Command, plan provision.Plan, ask provisionAsker, yes bool) (bool, error) {
	switch {
	case ask == nil && !yes:
		_, err := fmt.Fprintln(cmd.ErrOrStderr(), "plan only, nothing changed: run on a terminal to go ahead, or with --yes")
		return false, err
	case ask == nil && plan.Asks:
		return false, errors.New("you have to enter a GitHub token: run this on a terminal")
	case yes:
		return true, nil
	}
	return ask.Confirm("Go ahead? [y/N] ")
}

// renderProvision shows the plan: what frip will do, what it leaves to the user
// and what it left alone.
func renderProvision(w io.Writer, p provision.Plan) error {
	var b strings.Builder
	b.WriteString(p.Repo + ": this will\n")
	if len(p.Steps) == 0 {
		b.Reset()
		b.WriteString(p.Repo + ": nothing to add\n")
	}
	for _, s := range p.Steps {
		fmt.Fprintf(&b, "  %s\n", s.Text)
		for _, d := range s.Details {
			fmt.Fprintf(&b, "    %s\n", d)
		}
	}
	writeLeft(&b, p.Notes, p.Leave)
	_, err := io.WriteString(w, b.String())
	return err
}

// writeLeft writes what frip left alone, and what it leaves to the user.
func writeLeft(b *strings.Builder, notes []string, leave []add.Manual) {
	for _, n := range notes {
		fmt.Fprintf(b, "note: %s\n", n)
	}
	for _, m := range leave {
		fmt.Fprintf(b, "\n%s\n\n%s\n", m.Title, strings.TrimRight(m.Text, "\n"))
	}
}

// loginToHCP uses the login terraform login saved.
func loginToHCP() (provision.HCP, error) {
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
