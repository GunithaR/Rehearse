package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/GunithaR/Rehearse/internal/rehearsal"
	"github.com/GunithaR/Rehearse/internal/report"
)

// None of these commands should get as far as starting a rehearsal.
func TestExecute(t *testing.T) {
	dir := t.TempDir()
	schema := writeFile(t, dir, "schema.sql", "the schema")
	migration := writeFile(t, dir, "migration.sql", "the migration")
	empty := writeFile(t, dir, "empty.sql", " \n")
	missing := filepath.Join(dir, "missing.sql")

	tests := []struct {
		name       string
		args       []string
		wantCode   int
		wantStdout string
		wantStderr string
	}{
		{"no command shows help", []string{}, exitOK, "Usage:", ""},
		{"run help lists the flags", []string{"run", "--help"}, exitOK, "--migration", ""},
		{"unknown command", []string{"bogus"}, exitError, "", `unknown command "bogus"`},
		{"schema is required", []string{"run", "--migration", migration}, exitError, "", `"schema" not set`},
		{"migration is required", []string{"run", "--schema", schema}, exitError, "", `"migration" not set`},
		{"missing schema file", []string{"run", "--schema", missing, "--migration", migration}, exitError, "", "cannot read schema file"},
		{"missing migration file", []string{"run", "--schema", schema, "--migration", missing}, exitError, "", "cannot read migration file"},
		{"folder instead of a file", []string{"run", "--schema", dir, "--migration", migration}, exitError, "", "cannot read schema file"},
		{"empty migration file", []string{"run", "--schema", schema, "--migration", empty}, exitError, "", "is empty"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := func(context.Context, rehearsal.Options) (rehearsal.Result, error) {
				t.Error("a rehearsal started, but this command should not start one")
				return rehearsal.Result{}, nil
			}
			var stdout, stderr bytes.Buffer

			code := Execute(t.Context(), tt.args, &stdout, &stderr, fake)

			if code != tt.wantCode {
				t.Errorf("exit code = %d, want %d", code, tt.wantCode)
			}
			checkOutput(t, "stdout", stdout.String(), tt.wantStdout)
			checkOutput(t, "stderr", stderr.String(), tt.wantStderr)
		})
	}
}

func TestRunWritesReport(t *testing.T) {
	// The default report path is relative, so work inside a temporary folder.
	t.Chdir(t.TempDir())
	writeFile(t, ".", "schema.sql", "the schema")
	writeFile(t, ".", "migration.sql", "the migration")
	startedAt := time.Date(2027, 1, 4, 9, 0, 0, 0, time.UTC)
	fake := func(_ context.Context, opts rehearsal.Options) (rehearsal.Result, error) {
		want := rehearsal.Options{SchemaSQL: "the schema", MigrationSQL: "the migration"}
		if opts != want {
			t.Errorf("options = %+v, want %+v", opts, want)
		}
		return rehearsal.Result{
			PostgresImage:      "postgres:test",
			MigrationStartedAt: startedAt,
			MigrationTime:      12345678 * time.Nanosecond,
		}, nil
	}
	args := []string{"run", "--schema", "schema.sql", "--migration", "migration.sql"}

	t.Run("default path", func(t *testing.T) {
		var stdout, stderr bytes.Buffer

		if code := Execute(t.Context(), args, &stdout, &stderr, fake); code != exitOK {
			t.Fatalf("exit code = %d, want %d; stderr: %s", code, exitOK, &stderr)
		}

		checkOutput(t, "stdout", stdout.String(), "Migration finished in 12.35ms\nReport saved to report.json\n")
		checkOutput(t, "stderr", stderr.String(), "Starting Postgres")
		content, err := os.ReadFile("report.json")
		if err != nil {
			t.Fatal(err)
		}
		var got report.Report
		if err := json.Unmarshal(content, &got); err != nil {
			t.Fatal(err)
		}
		want := report.Report{
			Version: report.Version,
			Settings: report.Settings{
				SchemaFile:    "schema.sql",
				MigrationFile: "migration.sql",
				PostgresImage: "postgres:test",
			},
			Migration: report.NewMigration(startedAt, 12345678*time.Nanosecond),
		}
		if got != want {
			t.Errorf("report = %+v, want %+v", got, want)
		}
	})

	t.Run("path that cannot be written", func(t *testing.T) {
		var stdout, stderr bytes.Buffer

		code := Execute(t.Context(), append(args, "--report", "missing-folder/report.json"), &stdout, &stderr, fake)

		if code != exitError {
			t.Errorf("exit code = %d, want %d", code, exitError)
		}
		checkOutput(t, "stdout", stdout.String(), "Migration finished")
		checkOutput(t, "stderr", stderr.String(), "cannot write report")
	})
}

func TestExecuteReportsRehearsalError(t *testing.T) {
	file := writeFile(t, t.TempDir(), "file.sql", "SELECT 1;")
	fake := func(context.Context, rehearsal.Options) (rehearsal.Result, error) {
		return rehearsal.Result{}, errors.New("migration failed")
	}
	var stdout, stderr bytes.Buffer

	code := Execute(t.Context(), []string{"run", "--schema", file, "--migration", file}, &stdout, &stderr, fake)

	if code != exitError {
		t.Errorf("exit code = %d, want %d", code, exitError)
	}
	checkOutput(t, "stdout", stdout.String(), "")
	checkOutput(t, "stderr", stderr.String(), "rehearse: migration failed")
}

func writeFile(t *testing.T, dir, name, content string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

// checkOutput expects no output at all when want is empty.
func checkOutput(t *testing.T, stream, got, want string) {
	t.Helper()
	if want == "" && got != "" {
		t.Errorf("%s = %q, want it empty", stream, got)
	}
	if !strings.Contains(got, want) {
		t.Errorf("%s = %q, want it to contain %q", stream, got, want)
	}
}
