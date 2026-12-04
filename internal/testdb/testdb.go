package testdb

import (
	"context"
	"flag"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/testcontainers/testcontainers-go"
	tclog "github.com/testcontainers/testcontainers-go/log"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
)

const (
	dockerImage   = "postgres:16-alpine"
	dbName        = "watari"
	dbUsername    = "watari"
	dbPassword    = "watari"
	migrationGlob = "supabase/migrations/*_init_schema.sql"
)

type testDB struct {
	once      sync.Once
	dsn       string
	pool      *pgxpool.Pool
	ddl       string
	container *postgres.PostgresContainer
	err       error
}

var db testDB

func (db *testDB) start() {
	db.err = db.init()
}

func (db *testDB) init() error {
	path, err := migrationPath()
	if err != nil {
		return nil
	}

	ddl, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read migration: %w", err)
	}
	db.ddl = string(ddl)

	// silence testcontainers' docker/container logs; errors are still returned
	tclog.SetDefault(tclog.NewNoopLogger())

	ctx := context.Background()
	container, err := postgres.Run(ctx,
		dockerImage,
		postgres.WithDatabase(dbName),
		postgres.WithUsername(dbUsername),
		postgres.WithPassword(dbPassword),
		postgres.BasicWaitStrategies(),
	)

	if err != nil {
		return fmt.Errorf("start postgres container (docker running?): %w", err)
	}
	db.container = container

	db.dsn, err = container.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		return fmt.Errorf("connection string: %w", err)
	}

	db.pool, err = pgxpool.New(ctx, db.dsn)
	if err != nil {
		return fmt.Errorf("connect db: %w", err)
	}

	return nil
}

func Run(m *testing.M) int {
	flag.Parse()
	code := m.Run()

	if db.pool != nil {
		db.pool.Close()
	}

	if db.container != nil {
		if err := testcontainers.TerminateContainer(db.container); err != nil {
			fmt.Fprintf(os.Stderr, "testdb: terminate container: %v\n", err)
		}
	}

	return code
}

func Pool(t *testing.T) *pgxpool.Pool {
	t.Helper()

	if testing.Short() {
		t.Skip("testdb: skipping integration test in -short mode")
	}

	db.once.Do(db.start)
	if db.err != nil {
		if os.Getenv("CI") != "" {
			t.Fatalf("testdb: %v", db.err)
		}
		t.Skipf("testdb: skipping integration test: %v", db.err)
	}

	ctx := context.Background()

	schema := fmt.Sprintf("test_%016x", rand.Uint64())
	if _, err := db.pool.Exec(ctx, "CREATE SCHEMA "+schema); err != nil {
		t.Fatalf("testdb: create schema: %v", err)
	}
	t.Cleanup(func() {
		_, _ = db.pool.Exec(context.Background(), "DROP SCHEMA "+schema+" CASCADE")
	})

	cfg, err := pgxpool.ParseConfig(db.dsn)
	if err != nil {
		t.Fatalf("testdb: parse dsn: %v", err)
	}
	cfg.ConnConfig.RuntimeParams["search_path"] = schema

	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatalf("testdb: create pool: %v", err)
	}
	t.Cleanup(pool.Close)

	if _, err := pool.Exec(ctx, db.ddl); err != nil {
		t.Fatalf("testdb: apply migration: %v", err)
	}
	return pool
}

// Walks up the file tree until go.mod is found.
// Returns the absolute path to the project root
func migrationPath() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}

	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			break
		}

		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("%s is root, but no go.mod found", dir)
		}
		dir = parent
	}

	matches, err := filepath.Glob(filepath.Join(dir, migrationGlob))
	if err != nil {
		return "", err
	}
	if n := len(matches); n != 1 {
		return "", fmt.Errorf("want exactly 1 %s, found %d", migrationGlob, n)
	}

	return matches[0], nil
}
