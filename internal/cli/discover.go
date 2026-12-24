package cli

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/gotofritz/fripouille/internal/config"
	"github.com/gotofritz/fripouille/internal/gitx"
	"github.com/gotofritz/fripouille/internal/report"
	"github.com/gotofritz/fripouille/internal/scan"
)

func newDiscoverCmd() *cobra.Command {
	var root, format string
	cmd := &cobra.Command{
		Use:   "discover",
		Short: "Report which projects are under a folder, read-only",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := report.ValidateFormat(format); err != nil {
				return err
			}
			cfg, err := loadConfig()
			if err != nil {
				return err
			}
			res, err := scan.Run(cmd.Context(), scan.Options{
				Root:   pickRoot(root, cfg.Root),
				Config: cfg,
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
	cmd.Flags().StringVar(&root, "root", "", "folder to look in (default: root from config, else the current folder)")
	cmd.Flags().StringVar(&format, "format", "yaml", "output format: yaml or json")
	return cmd
}

// pickRoot chooses the root: --root when given, else the config's
// root, else the current folder.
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

// loadConfig reads the config file from its one location.
func loadConfig() (config.Config, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return config.Config{}, fmt.Errorf("find config: %w", err)
	}
	return config.Load(config.DefaultPath(os.Getenv, home))
}
