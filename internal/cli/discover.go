package cli

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"go.yaml.in/yaml/v3"

	"github.com/gotofritz/fripouille/internal/config"
	"github.com/gotofritz/fripouille/internal/gitx"
	"github.com/gotofritz/fripouille/internal/hub"
	"github.com/gotofritz/fripouille/internal/pulls"
	"github.com/gotofritz/fripouille/internal/report"
	"github.com/gotofritz/fripouille/internal/scan"
)

// discoverDeps are what discover takes from its surroundings, so tests
// can script the prompt.
type discoverDeps struct {
	prompter func(in io.Reader, out io.Writer) Prompter
	// terminal reports whether to prompt, given the command's streams.
	terminal func(in io.Reader, errOut io.Writer) bool
	getwd    func() (string, error)
	now      func() time.Time
	github   func() pulls.GitHub
}

func newDiscoverCmd(deps discoverDeps) *cobra.Command {
	var root, format string
	var create, ignoreNew, pr bool
	cmd := &cobra.Command{
		Use:   "discover",
		Short: "Report the projects under a folder and register new ones",
		Long: "Discover reports the projects under a folder. On a terminal it asks about each\n" +
			"new one: create its .fripouille.yml, ignore it, or skip it. The file is left\n" +
			"for you to commit.\n\n" +
			"With --pr it starts from the repository's default branch on GitHub instead,\n" +
			"changes nothing in the folder, and opens a pull request that adds the file,\n" +
			"for you to merge. It needs gh, signed in.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := report.ValidateFormat(format); err != nil {
				return err
			}
			if create && ignoreNew {
				return errors.New("--create and --ignore cannot be combined")
			}
			if pr && ignoreNew {
				return errors.New("--pr and --ignore cannot be combined")
			}
			su, err := loadEnv()
			if err != nil {
				return err
			}
			h, err := su.store.Hub()
			if err != nil {
				return err
			}
			before, _ := yaml.Marshal(h) //nolint:errcheck // plain strings and maps always marshal
			old, _ := su.store.Hub()     //nolint:errcheck // loaded just above
			rootDir, err := pickRoot(root, h)
			if err != nil {
				return err
			}
			tty := deps.terminal(cmd.InOrStdin(), cmd.ErrOrStderr())
			if tty || create || ignoreNew {
				// Check before any .fripouille.yml is written, so a store
				// that cannot be committed to changes nothing.
				if err := su.store.CheckClean(cmd.Context()); err != nil {
					return err
				}
			}
			git := gitx.NewRunner()
			var gh *onGitHub
			if pr {
				gh = &onGitHub{
					opts: pulls.Options{Git: git, GitHub: deps.github(), Now: deps.now},
					cfg:  su.cfg, out: cmd.ErrOrStderr(),
				}
				if err := gh.opts.GitHub.SignedIn(cmd.Context()); err != nil {
					return err
				}
			}
			var prompter Prompter
			if tty {
				prompter = deps.prompter(cmd.InOrStdin(), cmd.ErrOrStderr())
			}
			if err := offerUnignore(cmd.ErrOrStderr(), deps.getwd, rootDir, &h, prompter); err != nil {
				return err
			}
			res, err := scan.Run(cmd.Context(), scan.Options{
				Root:    rootDir,
				Config:  su.cfg,
				Git:     git,
				Ignored: h.Ignored,
			})
			if err != nil {
				return err
			}
			reg := registration{git: git, hub: &h, mode: Skip, gh: gh}
			switch {
			case tty:
				reg.prompter = prompter
			case create:
				reg.mode = Create
			case ignoreNew:
				reg.mode = Ignore
			}
			if err := reg.run(cmd.Context(), &res.Report); err != nil {
				return err
			}
			if after, _ := yaml.Marshal(h); !bytes.Equal(before, after) { //nolint:errcheck // as above
				if err := su.store.Commit(cmd.Context(), commitMessage(old, h), h, nil); err != nil {
					return err
				}
			}

			errOut := cmd.ErrOrStderr()
			var lines []string
			for _, w := range append(append(res.Warnings, missingInstances(h)...), reg.warnings...) {
				lines = append(lines, "warning: "+w)
			}
			lines = append(lines, summaries(res.Report)...)
			lines = append(lines, reg.hints...)
			lines = append(lines, reg.waitingLines()...)
			if len(reg.created) > 0 {
				lines = append(lines, "created .fripouille.yml, uncommitted: review and commit it in each of:")
				for _, c := range reg.created {
					lines = append(lines, "  "+c)
				}
			}
			for _, l := range lines {
				if _, err := fmt.Fprintln(errOut, l); err != nil {
					return err
				}
			}
			if err := report.Write(cmd.OutOrStdout(), res.Report, format); err != nil {
				return err
			}
			if len(reg.failed) > 0 {
				return fmt.Errorf("not registered: %s", strings.Join(reg.failed, ", "))
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&root, "root", "", "folder to look in (default: root from config, else the current folder)")
	cmd.Flags().StringVar(&format, "format", "yaml", "output format: yaml or json")
	cmd.Flags().BoolVar(&create, "create", false, "without a terminal, create .fripouille.yml in every new repository")
	cmd.Flags().BoolVar(&ignoreNew, "ignore", false, "without a terminal, add every new repository to the hub's ignored list")
	cmd.Flags().BoolVar(&pr, "pr", false, "create .fripouille.yml in a pull request on GitHub instead of in the folder")
	return cmd
}

// offerUnignore says when the working folder is on the hub's ignored
// list and, with a prompter, offers to remove the entry from h. It notes
// when the folder is outside root, where the scan will not find it.
func offerUnignore(errOut io.Writer, getwd func() (string, error), root string, h *hub.Hub, p Prompter) error {
	cwd, err := getwd()
	if err != nil {
		return fmt.Errorf("working folder: %w", err)
	}
	entry, err := scan.IgnoredBy(h.Ignored, cwd)
	if err != nil || entry == "" {
		return err
	}
	if p == nil {
		_, err := fmt.Fprintf(errOut, "%s is ignored by %q in the hub: run frip discover there on a terminal to stop ignoring it\n", cwd, entry)
		return err
	}
	ok, err := p.AskUnignore(cwd, entry, strings.ContainsAny(entry, "*?["))
	if err != nil || !ok {
		return err
	}
	h.Unignore(entry)
	if abs, err := filepath.Abs(root); err == nil {
		if rel, err := filepath.Rel(abs, cwd); err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			_, err := fmt.Fprintf(errOut, "%s is outside the root %s, so discover does not look there\n", cwd, abs)
			return err
		}
	}
	return nil
}

// pickRoot chooses the root: --root when given, else the hub's root,
// else the current folder (".").
func pickRoot(flagRoot string, h hub.Hub) (string, error) {
	if flagRoot != "" {
		return flagRoot, nil
	}
	root, err := h.RootDir()
	if err != nil || root == "" {
		return ".", err
	}
	return root, nil
}

// commitMessage names what discover changed in the hub.
func commitMessage(before, after hub.Hub) string {
	var registered, ignored, unignored []string
	for _, p := range before.Ignored {
		if !after.IsIgnored(p) {
			unignored = append(unignored, p)
		}
	}
	for name := range after.Instances {
		if _, ok := before.Instances[name]; !ok {
			registered = append(registered, name)
		}
	}
	for _, p := range after.Ignored {
		if !before.IsIgnored(p) {
			ignored = append(ignored, p)
		}
	}
	sort.Strings(registered)
	sort.Strings(ignored)
	var parts []string
	if len(registered) > 0 {
		parts = append(parts, "register "+strings.Join(registered, ", "))
	}
	if len(ignored) > 0 {
		parts = append(parts, "ignore "+strings.Join(ignored, ", "))
	}
	if len(unignored) > 0 {
		sort.Strings(unignored)
		parts = append(parts, "unignore "+strings.Join(unignored, ", "))
	}
	if len(parts) == 0 {
		return "discover: update the hub"
	}
	return "discover: " + strings.Join(parts, "; ")
}

// configPath is the config file's one location.
func configPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("find config: %w", err)
	}
	return config.DefaultPath(os.Getenv, home), nil
}
