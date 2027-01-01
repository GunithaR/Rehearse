// Package report defines report.json, the file that every rehearsal produces.
package report

import (
	"encoding/json"
	"fmt"
	"os"
	"time"
)

// Version is the format of report.json. Increase it when a field is removed,
// renamed or changes meaning. See docs/adr/006-versioned-report-json.md.
const Version = 0

// Report is the content of report.json.
type Report struct {
	Version   int       `json:"version"`
	Settings  Settings  `json:"settings"`
	Migration Migration `json:"migration"`
}

// Settings describes what was run, so a reader can repeat it.
type Settings struct {
	SchemaFile    string `json:"schema_file"`
	MigrationFile string `json:"migration_file"`
	PostgresImage string `json:"postgres_image"`
}

// Migration holds the measured times of the migration itself. They do not
// include starting Postgres or creating the schema.
type Migration struct {
	StartedAt  time.Time `json:"started_at"`
	FinishedAt time.Time `json:"finished_at"`
	DurationMS float64   `json:"duration_ms"`
}

// NewMigration works out the end time, so the three values always agree.
func NewMigration(startedAt time.Time, duration time.Duration) Migration {
	startedAt = startedAt.UTC()
	return Migration{
		StartedAt:  startedAt,
		FinishedAt: startedAt.Add(duration),
		DurationMS: float64(duration) / float64(time.Millisecond),
	}
}

// Write saves the report to path and replaces any older report there.
func Write(path string, r Report) error {
	content, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return fmt.Errorf("cannot create report: %w", err)
	}
	if err := os.WriteFile(path, append(content, '\n'), 0o644); err != nil {
		return fmt.Errorf("cannot write report: %w", err)
	}
	return nil
}
