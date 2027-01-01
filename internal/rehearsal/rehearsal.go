// Package rehearsal runs a migration against a temporary database.
package rehearsal

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/GunithaR/Rehearse/internal/postgres"
)

// Options holds the SQL for one rehearsal.
type Options struct {
	SchemaSQL    string
	MigrationSQL string
}

// Result holds what was measured.
type Result struct {
	MigrationTime time.Duration
}

// Run starts a temporary Postgres, applies the schema and runs the migration.
// The database is always removed at the end.
func Run(ctx context.Context, opts Options) (result Result, err error) {
	server, err := postgres.Start(ctx)
	if err != nil {
		return Result{}, err
	}
	defer func() {
		err = errors.Join(err, server.Stop())
	}()

	if _, err := execute(ctx, server, opts.SchemaSQL); err != nil {
		return Result{}, fmt.Errorf("schema failed: %w", err)
	}

	migrationTime, err := execute(ctx, server, opts.MigrationSQL)
	if err != nil {
		return Result{}, fmt.Errorf("migration failed: %w", err)
	}
	return Result{MigrationTime: migrationTime}, nil
}

// execute runs SQL on its own connection, so settings changed by the schema
// file cannot affect the migration. It times only the SQL, not connecting.
//
// Postgres runs several statements sent together as one transaction.
func execute(ctx context.Context, server *postgres.Server, sql string) (time.Duration, error) {
	conn, err := server.Connect(ctx)
	if err != nil {
		return 0, err
	}
	defer conn.Close(context.WithoutCancel(ctx))

	start := time.Now()
	_, err = conn.Exec(ctx, sql)
	return time.Since(start), err
}
