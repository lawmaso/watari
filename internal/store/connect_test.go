package store

import (
	"context"
	"errors"
	"fmt"
	"net"
	"strings"
	"testing"

	"watari/internal/testdb"
)

func TestConnect_Errors(t *testing.T) {
	t.Parallel()

	cancelled, cancel := context.WithCancel(context.Background())
	cancel()

	tests := []struct {
		name       string
		ctx        context.Context
		dsn        string
		wantPrefix string
		wantIs     error
	}{
		{"empty dsn", context.Background(), "", "DATABASE_URL not set", nil},
		{"malformed dsn", context.Background(), "postgres://watari@localhost:newports/watari", "connect db:", nil},
		{"unreachable host", context.Background(), closedPortDSN(t), "ping db:", nil},
		{"cancelled context", cancelled, closedPortDSN(t), "ping db:", context.Canceled},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			pool, err := Connect(tt.ctx, tt.dsn)
			if err == nil {
				pool.Close()
				t.Fatal("Connect returned nil error")
			}
			if pool != nil {
				t.Errorf("pool = %v, want nil on error", pool)
			}
			if !strings.HasPrefix(err.Error(), tt.wantPrefix) {
				t.Errorf("err = %q, want prefix %q", err, tt.wantPrefix)
			}
			if tt.wantIs != nil && !errors.Is(err, tt.wantIs) {
				t.Errorf("err = %v, want errors.Is %v", err, tt.wantIs)
			}
		})
	}
}

func TestConnect_Succeeds(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	pool, err := Connect(ctx, testdb.DSN(t))
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()

	var one int
	if err := pool.QueryRow(ctx, "SELECT 1").Scan(&one); err != nil || one != 1 {
		t.Errorf("SELECT 1 = %d, %v; want 1, nil", one, err)
	}
}

// closedPortDSN returns a DSN for a local port with no listener, so
// connection attempts are refused at once
func closedPortDSN(t *testing.T) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	port := ln.Addr().(*net.TCPAddr).Port
	if err := ln.Close(); err != nil {
		t.Fatalf("close listener: %v", err)
	}
	return fmt.Sprintf("postgres://watari:watari@127.0.0.1:%d/watari?sslmode=disable&connect_timeout=2", port)
}
