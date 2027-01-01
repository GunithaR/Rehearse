package postgres

import (
	"context"
	"testing"
)

func TestServerStartsAndStops(t *testing.T) {
	if testing.Short() {
		t.Skip("needs Docker")
	}
	t.Parallel()
	ctx := t.Context()

	server, err := Start(ctx)
	if err != nil {
		t.Fatal(err)
	}
	stopped := false
	t.Cleanup(func() {
		if !stopped {
			_ = server.Stop()
		}
	})

	conn, err := server.Connect(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var version int
	if err := conn.QueryRow(ctx, "SELECT current_setting('server_version_num')::int / 10000").Scan(&version); err != nil {
		t.Fatal(err)
	}
	if version != 18 {
		t.Errorf("Postgres version = %d, want 18", version)
	}
	_ = conn.Close(ctx)

	if err := server.Stop(); err != nil {
		t.Fatal(err)
	}
	stopped = true
	if _, err := server.Connect(ctx); err == nil {
		t.Error("Postgres still accepts connections after Stop")
	}
}

func TestStartReportsFailure(t *testing.T) {
	if testing.Short() {
		t.Skip("needs Docker")
	}
	t.Parallel()
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	if _, err := Start(ctx); err == nil {
		t.Error("Start succeeded with a cancelled context")
	}
}
