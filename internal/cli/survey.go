package cli

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/gotofritz/fripouille/internal/config"
	"github.com/gotofritz/fripouille/internal/gitx"
	"github.com/gotofritz/fripouille/internal/report"
	"github.com/gotofritz/fripouille/internal/survey"
)

func newSurveyCmd() *cobra.Command {
	var root, configPath, format string
	cmd := &cobra.Command{
		Use:   "survey",
		Short: "Report which projects are under a folder, read-only",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := report.ValidateFormat(format); err != nil {
				return err
			}
			cfg, err := loadConfig(configPath)
			if err != nil {
				return err
			}
			res, err := survey.Run(cmd.Context(), survey.Options{
				Root:   pickRoot(root, cfg.Survey.Root),
				Config: cfg.Survey,
				Git:    gitx.NewRunner(),
			})
			if err != nil {
				return err
			}
			for _, w := range res.Warnings {
				if _, err := fmt.Fprintf(cmd.ErrOrStderr(), "warning: %s\n", w); err != nil {
					return err
				}
			}
			return report.Write(cmd.OutOrStdout(), res.Report, format)
		},
	}
	cmd.Flags().StringVar(&root, "root", "", "folder to survey (default: survey.root from config, else the current folder)")
	cmd.Flags().StringVar(&configPath, "config", "", "config file (default $XDG_CONFIG_HOME/fripouille/fripouille.yml)")
	cmd.Flags().StringVar(&format, "format", "yaml", "output format: yaml or json")
	return cmd
}

// pickRoot chooses the survey root: --root when given, else the config's
// survey.root, else the current folder.
func pickRoot(flagRoot, configRoot string) string {
	switch {
	case flagRoot != "":
		return flagRoot
	case configRoot != "":
		return configRoot
	default:
		return "."
	}
}

// loadConfig reads the --config file, or the default one when path is empty.
func loadConfig(path string) (config.Config, error) {
	if path != "" {
		return config.Load(path, true)
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return config.Config{}, fmt.Errorf("find config: %w", err)
	}
	return config.Load(config.DefaultPath(os.Getenv, home), false)
}
