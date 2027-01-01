package cli

import (
	"errors"
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var errNotImplemented = errors.New("running a migration is not implemented yet")

type runOptions struct {
	schemaPath    string
	migrationPath string
}

func newRunCommand() *cobra.Command {
	var opts runOptions

	cmd := &cobra.Command{
		Use:     "run",
		Short:   "Run one migration file and report the result",
		Example: "  rehearse run --schema schema.sql --migration add_index.sql",
		Args:    cobra.NoArgs,
		RunE: func(_ *cobra.Command, _ []string) error {
			return run(opts)
		},
	}

	cmd.Flags().StringVar(&opts.schemaPath, "schema", "", "SQL file that creates the tables")
	cmd.Flags().StringVar(&opts.migrationPath, "migration", "", "SQL file with the migration to rehearse")
	// These only fail if the flag name is misspelled, which the tests catch.
	_ = cmd.MarkFlagRequired("schema")
	_ = cmd.MarkFlagRequired("migration")
	return cmd
}

func run(opts runOptions) error {
	if err := checkFile("schema", opts.schemaPath); err != nil {
		return err
	}
	if err := checkFile("migration", opts.migrationPath); err != nil {
		return err
	}
	return errNotImplemented
}

// checkFile reports a problem with an input file before any slow work starts.
func checkFile(name, path string) error {
	info, err := os.Stat(path)
	if err != nil {
		return fmt.Errorf("cannot read %s file: %w", name, err)
	}
	if info.IsDir() {
		return fmt.Errorf("%s file %q is a directory", name, path)
	}
	return nil
}
