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
	"github.com/gotofritz/fripouille/internal/setup"
	"github.com/gotofritz/fripouille/internal/strand"
)

// setupAsker asks the user what frip setup has to know.
type setupAsker interface {
	confirmer
	// Pick has the user choose one of names.
	Pick(question string, names []string) (string, error)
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
	var renew, yes bool
	cmd := &cobra.Command{
		Use:   "setup <strand>",
		Short: "Give this repository a strand: what it is missing, on a new branch",
		Long: "Setup adds the units of a strand that this repository is missing, and a first\n" +
			"version of the files that are its own, on a new branch frip/setup-<strand>.\n" +
			"Your checked-out branch, index and files are not changed, and nothing is pushed.\n\n" +
			"frip setup github also sees to what the settings need outside the repository:\n" +
			"a workspace in HCP Terraform, and Actions variables and secrets on GitHub.\n\n" +
			"It shows everything first and asks once. What is there already is left alone, so\n" +
			"it can be run again.",
		Example: "  frip setup make\n  frip setup make --component ui\n  frip setup github\n  frip setup github --renew",
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := findStrand(args[0])
			if err != nil {
				return err
			}
			if _, ok := s.(strand.Needer); !ok {
				for _, name := range []string{"org", "workspace", "renew"} {
					if cmd.Flags().Changed(name) {
						return fmt.Errorf("--%s is for frip setup github", name)
					}
				}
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
				Cwd: cwd, Component: component, Strand: s,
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
			plan, err := setup.Make(cmd.Context(), opts)
			if err != nil {
				return err
			}
			if err := renderSetup(cmd.OutOrStdout(), plan); err != nil || len(plan.Steps) == 0 {
				return err
			}
			switch {
			case ask == nil && !yes:
				_, err := fmt.Fprintln(cmd.ErrOrStderr(), "plan only, nothing changed: run on a terminal to go ahead, or with --yes")
				return err
			case ask == nil && plan.Asks:
				return errors.New("you have to enter a GitHub token: run this on a terminal")
			case !yes:
				if ok, err := ask.Confirm("Go ahead? [y/N] "); err != nil || !ok {
					return err
				}
			}
			var failed error
			err = setup.Apply(cmd.Context(), plan, func(msg string) {
				_, err := fmt.Fprintln(cmd.ErrOrStderr(), msg)
				failed = errors.Join(failed, err)
			})
			return errors.Join(err, failed)
		},
	}
	cmd.Flags().StringVar(&component, "component", "", "component path in the repository, for make (default: the component holding the current folder)")
	cmd.Flags().BoolVar(&yes, "yes", false, "go ahead without asking")
	cmd.Flags().StringVar(&org, "org", "", "github: the HCP Terraform organization (default: your only one)")
	cmd.Flags().StringVar(&workspace, "workspace", "", "github: the HCP Terraform workspace (default: <repository>-workspace)")
	cmd.Flags().BoolVar(&renew, "renew", false, "github: replace both tokens")
	return cmd
}

// renderSetup shows the plan: what frip will do, what it leaves to the user
// and what it left alone.
func renderSetup(w io.Writer, p setup.Plan) error {
	var b strings.Builder
	if len(p.Steps) == 0 {
		fmt.Fprintf(&b, "%s: nothing to add\n", p.Subject)
	} else {
		fmt.Fprintf(&b, "%s: this will\n", p.Subject)
	}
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
