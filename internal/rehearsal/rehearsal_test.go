package rehearsal

import (
	"strings"
	"testing"
	"time"
)

const ordersSchema = "CREATE TABLE orders (id bigint PRIMARY KEY, customer_id bigint NOT NULL);"

func TestRun(t *testing.T) {
	if testing.Short() {
		t.Skip("needs Docker")
	}

	tests := []struct {
		name      string
		schema    string
		migration string
		minTime   time.Duration
		wantErr   string
	}{
		{
			name:      "migration time is measured",
			schema:    ordersSchema,
			migration: "ALTER TABLE orders ADD COLUMN note text; SELECT pg_sleep(0.3);",
			minTime:   300 * time.Millisecond,
		},
		{
			name:      "a concurrent index can run",
			schema:    ordersSchema,
			migration: "CREATE INDEX CONCURRENTLY ON orders (customer_id);",
		},
		{
			name:      "schema settings do not reach the migration",
			schema:    ordersSchema + "SET search_path = '';",
			migration: "ALTER TABLE orders ADD COLUMN note text;",
		},
		{
			name:      "broken schema",
			schema:    "CREATE TABEL orders ();",
			migration: "SELECT 1;",
			wantErr:   "schema failed",
		},
		{
			name:      "broken migration",
			schema:    ordersSchema,
			migration: "ALTER TABLE missing ADD COLUMN note text;",
			wantErr:   `migration failed: ERROR: relation "missing" does not exist`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			before := time.Now()
			result, err := Run(t.Context(), Options{SchemaSQL: tt.schema, MigrationSQL: tt.migration})

			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("error = %v, want it to contain %q", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if result.MigrationTime <= tt.minTime {
				t.Errorf("migration time = %v, want more than %v", result.MigrationTime, tt.minTime)
			}
			if result.MigrationStartedAt.Before(before) || result.MigrationStartedAt.After(time.Now()) {
				t.Errorf("migration start = %v, want a time during this test", result.MigrationStartedAt)
			}
			if result.PostgresImage != "postgres:18" {
				t.Errorf("Postgres image = %q, want postgres:18", result.PostgresImage)
			}
		})
	}
}
