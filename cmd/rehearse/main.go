// Command rehearse runs a Postgres migration under simulated traffic.
package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/GunithaR/Rehearse/internal/cli"
	"github.com/GunithaR/Rehearse/internal/rehearsal"
)

func main() {
	// Ctrl+C cancels ctx, which gives the program time to remove the database.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	code := cli.Execute(ctx, os.Args[1:], os.Stdout, os.Stderr, rehearsal.Run)
	stop()
	os.Exit(code)
}
