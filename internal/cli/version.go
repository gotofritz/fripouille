package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

// version is set at build time through -ldflags (Makefile, .goreleaser.yml).
var version = "dev"

func newVersionCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print version",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			_, err := fmt.Fprintf(cmd.OutOrStdout(), "frip %s\n", version)
			return err
		},
	}
}
