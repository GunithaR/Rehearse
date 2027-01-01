// Package cli defines the rehearse commands and turns errors into messages.
package cli

import (
	"fmt"
	"io"

	"github.com/spf13/cobra"
)

// Exit codes. Code 1 is reserved for a migration that fails its rehearsal, so
// CI can tell "this migration is risky" apart from "the tool could not run".
const (
	exitOK    = 0
	exitError = 2
)

// Execute runs the command line and returns the process exit code. It is the
// only place that prints errors.
func Execute(args []string, stdout, stderr io.Writer) int {
	root := newRootCommand()
	root.SetArgs(args)
	root.SetOut(stdout)
	root.SetErr(stderr)

	if err := root.Execute(); err != nil {
		fmt.Fprintf(stderr, "rehearse: %v\n", err)
		return exitError
	}
	return exitOK
}

func newRootCommand() *cobra.Command {
	root := &cobra.Command{
		Use:   "rehearse",
		Short: "Rehearse a Postgres migration under simulated traffic",
		// Execute prints errors itself, so cobra must not print them too.
		SilenceErrors: true,
		SilenceUsage:  true,
	}
	root.AddCommand(newRunCommand())
	return root
}
