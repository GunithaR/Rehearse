package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestExecute(t *testing.T) {
	dir := t.TempDir()
	sqlFile := filepath.Join(dir, "file.sql")
	if err := os.WriteFile(sqlFile, []byte("SELECT 1;"), 0o600); err != nil {
		t.Fatal(err)
	}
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
		{"schema is required", []string{"run", "--migration", sqlFile}, exitError, "", `"schema" not set`},
		{"migration is required", []string{"run", "--schema", sqlFile}, exitError, "", `"migration" not set`},
		{"missing schema file", []string{"run", "--schema", missing, "--migration", sqlFile}, exitError, "", "cannot read schema file"},
		{"missing migration file", []string{"run", "--schema", sqlFile, "--migration", missing}, exitError, "", "cannot read migration file"},
		{"directory instead of a file", []string{"run", "--schema", dir, "--migration", sqlFile}, exitError, "", "is a directory"},
		{"valid files reach the unfinished engine", []string{"run", "--schema", sqlFile, "--migration", sqlFile}, exitError, "", "not implemented yet"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer

			code := Execute(tt.args, &stdout, &stderr)

			if code != tt.wantCode {
				t.Errorf("exit code = %d, want %d", code, tt.wantCode)
			}
			checkOutput(t, "stdout", stdout.String(), tt.wantStdout)
			checkOutput(t, "stderr", stderr.String(), tt.wantStderr)
		})
	}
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
