package cli

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/spf13/cobra"
	"go.yaml.in/yaml/v3"

	"github.com/gotofritz/fripouille/internal/config"
	"github.com/gotofritz/fripouille/internal/gitx"
	"github.com/gotofritz/fripouille/internal/hub"
	"github.com/gotofritz/fripouille/internal/report"
	"github.com/gotofritz/fripouille/internal/scan"
)

// discoverDeps are what discover takes from its surroundings, so tests
// can script the prompt.
type discoverDeps struct {
	prompter func(in io.Reader, out io.Writer) Prompter
	// terminal reports whether to prompt, given the command's streams.
	terminal func(in io.Reader, errOut io.Writer) bool
}

func newDiscoverCmd(deps discoverDeps) *cobra.Command {
	var root, format string
	var create, ignoreNew bool
	cmd := &cobra.Command{
		Use:   "discover",
		Short: "Report the projects under a folder and register new ones",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := report.ValidateFormat(format); err != nil {
				return err
			}
			if create && ignoreNew {
				return errors.New("--create and --ignore cannot be combined")
			}
			path, err := configPath()
			if err != nil {
				return err
			}
			cfg, err := config.Load(path)
			if err != nil {
				return err
			}
			hubPath := hub.Path(path)
			h, err := hub.Load(hubPath)
			if err != nil {
				return err
			}
			before, _ := yaml.Marshal(h) //nolint:errcheck // plain strings and maps always marshal
			rootDir, err := pickRoot(root, h)
			if err != nil {
				return err
			}
			git := gitx.NewRunner()
			res, err := scan.Run(cmd.Context(), scan.Options{
				Root:    rootDir,
				Config:  cfg,
				Git:     git,
				Ignored: h.Ignored,
			})
			if err != nil {
				return err
			}
			reg := registration{git: git, hub: &h, mode: Skip}
			switch {
			case deps.terminal(cmd.InOrStdin(), cmd.ErrOrStderr()):
				reg.prompter = deps.prompter(cmd.InOrStdin(), cmd.ErrOrStderr())
			case create:
				reg.mode = Create
			case ignoreNew:
				reg.mode = Ignore
			}
			if err := reg.run(cmd.Context(), &res.Report); err != nil {
				return err
			}
			if after, _ := yaml.Marshal(h); !bytes.Equal(before, after) { //nolint:errcheck // as above
				if err := hub.Save(hubPath, h); err != nil {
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
			return report.Write(cmd.OutOrStdout(), res.Report, format)
		},
	}
	cmd.Flags().StringVar(&root, "root", "", "folder to look in (default: root from config, else the current folder)")
	cmd.Flags().StringVar(&format, "format", "yaml", "output format: yaml or json")
	cmd.Flags().BoolVar(&create, "create", false, "without a terminal, create .fripouille.yml in every new repository")
	cmd.Flags().BoolVar(&ignoreNew, "ignore", false, "without a terminal, add every new repository to the hub's ignored list")
	return cmd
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

// configPath is the config file's one location.
func configPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("find config: %w", err)
	}
	return config.DefaultPath(os.Getenv, home), nil
}
