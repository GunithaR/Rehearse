package report

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

// The viewer depends on these exact names. If this test fails because a field
// was renamed or removed, increase Version.
const wantJSON = `{
  "version": 0,
  "settings": {
    "schema_file": "schema.sql",
    "migration_file": "add_index.sql",
    "postgres_image": "postgres:18"
  },
  "migration": {
    "started_at": "2027-01-04T03:30:00Z",
    "finished_at": "2027-01-04T03:30:01.5Z",
    "duration_ms": 1500
  }
}
`

func TestWrite(t *testing.T) {
	path := filepath.Join(t.TempDir(), "report.json")
	// 09:00 in Sri Lanka must be saved as 03:30 UTC.
	sriLanka := time.FixedZone("+0530", 5*60*60+30*60)
	startedAt := time.Date(2027, 1, 4, 9, 0, 0, 0, sriLanka)

	err := Write(path, Report{
		Version: Version,
		Settings: Settings{
			SchemaFile:    "schema.sql",
			MigrationFile: "add_index.sql",
			PostgresImage: "postgres:18",
		},
		Migration: NewMigration(startedAt, 1500*time.Millisecond),
	})
	if err != nil {
		t.Fatal(err)
	}

	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != wantJSON {
		t.Errorf("report =\n%s\nwant\n%s", got, wantJSON)
	}
}

func TestWriteReportsFailure(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing-folder", "report.json")

	if err := Write(path, Report{}); err == nil {
		t.Error("Write succeeded in a folder that does not exist")
	}
}
