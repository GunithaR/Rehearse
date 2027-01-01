package cli

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/GunithaR/Rehearse/internal/rehearsal"
	"github.com/GunithaR/Rehearse/internal/report"
)

type runOptions struct {
	schemaPath    string
	migrationPath string
	reportPath    string
}

func newRunCommand(rehearse Rehearser) *cobra.Command {
	var opts runOptions

	cmd := &cobra.Command{
		Use:     "run",
		Short:   "Run one migration file and report the result",
		Example: "  rehearse run --schema schema.sql --migration add_index.sql",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return run(cmd, opts, rehearse)
		},
	}

	cmd.Flags().StringVar(&opts.schemaPath, "schema", "", "SQL file that creates the tables")
	cmd.Flags().StringVar(&opts.migrationPath, "migration", "", "SQL file with the migration to rehearse")
	cmd.Flags().StringVar(&opts.reportPath, "report", "report.json", "where to save the report")
	// These only fail if the flag name is misspelled, which the tests catch.
	_ = cmd.MarkFlagRequired("schema")
	_ = cmd.MarkFlagRequired("migration")
	return cmd
}

func run(cmd *cobra.Command, opts runOptions, rehearse Rehearser) error {
	// Read both files first, so a wrong path fails before the slow work starts.
	schemaSQL, err := readSQL("schema", opts.schemaPath)
	if err != nil {
		return err
	}
	migrationSQL, err := readSQL("migration", opts.migrationPath)
	if err != nil {
		return err
	}

	cmd.PrintErrln("Starting Postgres in Docker (the first run also downloads it)...")
	result, err := rehearse(cmd.Context(), rehearsal.Options{
		SchemaSQL:    schemaSQL,
		MigrationSQL: migrationSQL,
	})
	if err != nil {
		return err
	}

	fmt.Fprintf(cmd.OutOrStdout(), "Migration finished in %v\n", result.MigrationTime.Round(10*time.Microsecond))
	
	err = report.Write(opts.reportPath, report.Report{
		Version: report.Version,
		Settings: report.Settings{
			SchemaFile:    opts.schemaPath,
			MigrationFile: opts.migrationPath,
			PostgresImage: result.PostgresImage,
		},
		Migration: report.NewMigration(result.MigrationStartedAt, result.MigrationTime),
	})
	if err != nil {
		return err
	}
	fmt.Fprintf(cmd.OutOrStdout(), "Report saved to %s\n", opts.reportPath)
	return nil
}

func readSQL(name, path string) (string, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("cannot read %s file: %w", name, err)
	}
	if strings.TrimSpace(string(content)) == "" {
		return "", fmt.Errorf("%s file %q is empty", name, path)
	}
	return string(content), nil
}
