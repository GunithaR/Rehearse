package cli

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/GunithaR/Rehearse/internal/rehearsal"
)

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
		{"successful run", []string{"run", "--schema", schema, "--migration", migration}, exitOK, "Migration finished in 12.35ms", "Starting Postgres"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// This fake checks what it receives and does not need Docker.
			fake := func(_ context.Context, opts rehearsal.Options) (rehearsal.Result, error) {
				want := rehearsal.Options{SchemaSQL: "the schema", MigrationSQL: "the migration"}
				if opts != want {
					t.Errorf("options = %+v, want %+v", opts, want)
				}
				return rehearsal.Result{MigrationTime: 12345678 * time.Nanosecond}, nil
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
