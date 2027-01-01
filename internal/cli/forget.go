package cli

import (
	"errors"
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/gotofritz/fripouille/internal/forget"
	"github.com/gotofritz/fripouille/internal/instance"
	"github.com/gotofritz/fripouille/internal/pulls"
)

// newForgetCmd builds the forget command, which takes the same from its
// surroundings as update.
func newForgetCmd(deps updateDeps) *cobra.Command {
	var pr, yes bool
	cmd := &cobra.Command{
		Use:   "forget [<name>]",
		Short: "Stop managing a repository",
		Long: "Forget takes a repository out of frip: this one, or elsewhere the one you name,\n" +
			"by its name in the hub. It deletes .fripouille.yml there, for you to commit,\n" +
			"removes the repository from the hub, and ignores its folder from now on.\n" +
			"It asks once. Of a folder that no longer exists, only the hub's entry goes.\n\n" +
			"Everything else stays: the files that frip copied there, which now belong to the\n" +
			"repository, and the versions that came from it. To take it back, run frip discover\n" +
			"in its folder.\n\n" +
			"With --pr it deletes the file in a pull request instead, and changes nothing in\n" +
			"the folder. GitHub merges it once its required checks pass. It needs gh, signed in.",
		Example: "  frip forget\n  frip forget docs\n  frip forget docs --pr",
		Args:    cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			su, err := loadEnv()
			if err != nil {
				return err
			}
			opts := forget.Options{Git: su.store.Git(), Store: su.store}
			if opts.Cwd, err = deps.getwd(); err != nil {
				return fmt.Errorf("working folder: %w", err)
			}
			if len(args) > 0 {
				opts.Name = args[0]
			}
			if pr {
				opts.Pulls = &pulls.Options{Git: opts.Git, GitHub: deps.github(), Now: deps.now, Sleep: deps.sleep}
			}
			p, err := forget.Make(cmd.Context(), opts)
			if err != nil {
				return err
			}
			if !yes {
				if !deps.terminal(cmd.InOrStdin(), cmd.ErrOrStderr()) {
					return errors.New("nothing changed: forget asks first, so run it on a terminal, or with --yes")
				}
				ok, err := deps.confirmer(cmd.InOrStdin(), cmd.ErrOrStderr()).Confirm(forgetQuestion(p))
				if err != nil || !ok {
					return err
				}
			}
			return applyForget(cmd, opts, p)
		},
	}
	cmd.Flags().BoolVar(&pr, "pr", false, "delete .fripouille.yml in a pull request on GitHub instead of in the folder")
	cmd.Flags().BoolVar(&yes, "yes", false, "go ahead without asking")
	return cmd
}

func forgetQuestion(p forget.Plan) string {
	var what string
	switch {
	case p.Gone:
		what = fmt.Sprintf("%s no longer exists, so only remove it from the hub", p.Dir)
	case p.Repo != "":
		what = fmt.Sprintf("delete %s in a pull request in %s, which merges by itself when its checks pass, and ignore %s from now on", instance.FileName, p.Repo, p.Dir)
	case p.File != "":
		what = fmt.Sprintf("delete %s, and ignore the folder from now on", p.File)
	default:
		what = fmt.Sprintf("ignore %s from now on", p.Dir)
	}
	return p.Name + ": " + what + ". Go ahead? [y/N] "
}

// applyForget carries p out, and says what is left to do.
func applyForget(cmd *cobra.Command, opts forget.Options, p forget.Plan) error {
	out := cmd.OutOrStdout()
	res, err := forget.Apply(cmd.Context(), opts, p)
	if res.Pull.URL != "" {
		if _, err := fmt.Fprintln(out, "opened "+res.Pull.URL); err != nil {
			return err
		}
	}
	if err != nil {
		return err
	}
	if res.Pull.URL != "" {
		report := &pullReport{out: out, opts: *opts.Pulls}
		if err := report.opened(cmd.Context(), res.Pull); err != nil {
			return err
		}
	}
	lines := []string{"forgot " + p.Name}
	if p.Waits != "" {
		lines = append(lines, "close "+p.Waits+", which would add "+instance.FileName)
	}
	switch {
	case res.Deleted:
		lines = append(lines,
			"deleted "+p.File+": commit that when you are ready",
			"to take it back, restore that file with git, then run frip discover in the folder")
	case res.Pull.URL != "":
		lines = append(lines,
			"once it is merged, run git pull in "+p.Dir+": until then the file is still there",
			"to take it back, run frip discover in the folder")
	case !p.Gone:
		lines = append(lines, "to take it back, run frip discover in "+p.Dir)
	}
	_, err = fmt.Fprintln(out, strings.Join(lines, "\n"))
	return err
}
