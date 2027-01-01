// Package cli defines the rehearse commands and turns errors into messages.
package cli

import (
	"context"
	"fmt"
	"io"

	"github.com/spf13/cobra"

	"github.com/GunithaR/Rehearse/internal/rehearsal"
)

// Exit codes. Code 1 is reserved for a migration that fails its rehearsal, so
// CI can tell "this migration is risky" apart from "the tool could not run".
const (
	exitOK    = 0
	exitError = 2
)

// Rehearser runs one rehearsal. main passes in the real one, and tests pass in
// a fake one that does not need Docker.
type Rehearser func(context.Context, rehearsal.Options) (rehearsal.Result, error)

// Execute runs the command line and returns the process exit code. It is the
// only place that prints errors.
func Execute(ctx context.Context, args []string, stdout, stderr io.Writer, rehearse Rehearser) int {
	root := newRootCommand(rehearse)
	root.SetArgs(args)
	root.SetOut(stdout)
	root.SetErr(stderr)

	if err := root.ExecuteContext(ctx); err != nil {
		fmt.Fprintf(stderr, "rehearse: %v\n", err)
		return exitError
	}
	return exitOK
}

func newRootCommand(rehearse Rehearser) *cobra.Command {
	root := &cobra.Command{
		Use:   "rehearse",
		Short: "Rehearse a Postgres migration under simulated traffic",
		// Execute prints errors itself, so cobra must not print them too.
		SilenceErrors: true,
		SilenceUsage:  true,
	}
	root.AddCommand(newRunCommand(rehearse))
	return root
}
