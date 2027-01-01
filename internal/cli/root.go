// Package cli holds the frip commands.
package cli

import (
	"context"
	"io"
	"os"
	"os/signal"
	"runtime"
	"syscall"
	"time"

	"github.com/spf13/cobra"
)

// New returns the root cobra command.
func New() *cobra.Command {
	root := &cobra.Command{
		Use:   "frip",
		Short: "Keep your repositories in sync",
		PersistentPreRunE: func(cmd *cobra.Command, _ []string) error {
			// Arguments are valid by now, so a later failure is not misuse and
			// the usage text would only bury the error.
			cmd.SilenceUsage = true
			if needsStore(cmd) {
				return requireStore()
			}
			return nil
		},
	}
	root.AddCommand(newVersionCmd())
	root.AddCommand(newDiscoverCmd(discoverDeps{
		prompter: newTerminalPrompter,
		terminal: func(in io.Reader, errOut io.Writer) bool { return isTerminal(in) && isTerminal(errOut) },
		getwd:    os.Getwd,
		now:      time.Now,
		github:   newGitHub,
	}))
	root.AddCommand(newStatusCmd(os.Getwd))
	onGitHub := updateDeps{
		confirmer: newTerminalConfirmer,
		terminal:  func(in io.Reader, errOut io.Writer) bool { return isTerminal(in) && isTerminal(errOut) },
		getwd:     os.Getwd,
		now:       time.Now,
		github:    newGitHub,
		sleep:     sleep,
	}
	root.AddCommand(newAdoptCmd(onGitHub))
	root.AddCommand(newDoctorCmd())
	root.AddCommand(newUpdateCmd(onGitHub))
	root.AddCommand(newForgetCmd(onGitHub))
	root.AddCommand(newProvisionCmd(provisionDeps{
		asker:    newTerminalProvisionAsker,
		terminal: func(in io.Reader, errOut io.Writer) bool { return isTerminal(in) && isTerminal(errOut) },
		getwd:    os.Getwd,
		now:      time.Now,
		hcp:      loginToHCP,
		open:     openBrowser(runtime.GOOS),
		github:   newGitHub,
		sleep:    sleep,
	}))
	root.AddCommand(newNewCmd(newDeps{
		asker:    newTerminalNewAsker,
		terminal: func(in io.Reader, errOut io.Writer) bool { return isTerminal(in) && isTerminal(errOut) },
	}))
	root.AddCommand(newInitCmd(initDeps{
		asker:    newTerminalAsker,
		terminal: func(in io.Reader, errOut io.Writer) bool { return isTerminal(in) && isTerminal(errOut) },
		getwd:    os.Getwd,
	}))
	return root
}

// Execute runs the CLI and returns its exit code. Ctrl-C (SIGINT) or SIGTERM
// cancels the context the commands run with.
func Execute() int {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// Cobra has already written the error to stderr.
	if err := New().ExecuteContext(ctx); err != nil {
		return 1
	}
	return 0
}
