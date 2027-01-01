// Package postgres starts a temporary Postgres server in Docker.
package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/log"
	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"
)

// Image is the Docker image of the temporary server.
const Image = "postgres:18"

const stopTimeout = 30 * time.Second

// The Docker library prints setup details by default. Failures still come back
// as errors, so its log output is turned off.
func init() {
	log.SetDefault(log.NewNoopLogger())
}

// Server is a running temporary Postgres server.
type Server struct {
	container *tcpostgres.PostgresContainer
	url       string
}

// Start runs Postgres in Docker and waits until it accepts connections.
// The caller must call Stop when it is done.
func Start(ctx context.Context) (*Server, error) {
	container, err := tcpostgres.Run(ctx, Image, tcpostgres.BasicWaitStrategies())
	server := &Server{container: container}
	if err != nil {
		// A container can exist even when starting it failed.
		return nil, errors.Join(fmt.Errorf("cannot start Postgres (is Docker running?): %w", err), server.Stop())
	}

	server.url, err = container.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		return nil, errors.Join(fmt.Errorf("cannot get the Postgres address: %w", err), server.Stop())
	}
	return server, nil
}

// Connect opens a new connection. The caller must close it.
func (s *Server) Connect(ctx context.Context) (*pgx.Conn, error) {
	conn, err := pgx.Connect(ctx, s.url)
	if err != nil {
		return nil, fmt.Errorf("cannot connect to Postgres: %w", err)
	}
	return conn, nil
}

// Stop removes the container and its data. It uses its own time limit, so it
// still works after the user presses Ctrl+C.
func (s *Server) Stop() error {
	ctx, cancel := context.WithTimeout(context.Background(), stopTimeout)
	defer cancel()

	if err := testcontainers.TerminateContainer(s.container, testcontainers.StopContext(ctx)); err != nil {
		return fmt.Errorf("cannot remove the Postgres container: %w", err)
	}
	return nil
}
