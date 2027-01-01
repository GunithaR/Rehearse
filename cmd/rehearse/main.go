// Command rehearse runs a Postgres migration under simulated traffic.
package main

import (
	"os"

	"github.com/GunithaR/Rehearse/internal/cli"
)

func main() {
	os.Exit(cli.Execute(os.Args[1:], os.Stdout, os.Stderr))
}
