package testdb

import (
	"context"
	"flag"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"sort"
	"strings"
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
	migrationGlob = "supabase/migrations/*.sql"

	// Grant files that name supabase roles should not
	// exist in per-test schemas, skip them
	grantsSuffix = "_grants.sql"

	// Supabase installs extensions here; tests share one copy of each
	extensionsSchema = "extensions"
)

type testDB struct {
	once      sync.Once
	dsn       string
	pool      *pgxpool.Pool
	ddl       []migration
	container *postgres.PostgresContainer
	err       error
}

var db testDB

func (db *testDB) start() {
	db.err = db.init()
}

type migration struct {
	name string
	sql  string
}

func (db *testDB) init() error {
	paths, err := migrationPaths()
	if err != nil {
		return fmt.Errorf("find migrations: %w", err)
	}

	for _, path := range paths {
		ddl, err := os.ReadFile(path)
		if err != nil {
			return fmt.Errorf("read migration: %w", err)
		}
		db.ddl = append(db.ddl, migration{filepath.Base(path), string(ddl)})
	}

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

	// created once up front so parallel tests never race on CREATE EXTENSION
	if _, err := db.pool.Exec(ctx,
		"CREATE SCHEMA "+extensionsSchema+"; "+
			"CREATE EXTENSION pg_trgm WITH SCHEMA "+extensionsSchema,
	); err != nil {
		return fmt.Errorf("create extensions: %w", err)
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

// ensure starts the shared container on first use. Skips in -short mode
// or when the container cannot start (fails instead when CI is set)
func ensure(t *testing.T) {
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
}

// DSN returns the connection string of the shared test database. Callers get
// the default schema, not an isolated one: use Pool for tests that write
func DSN(t *testing.T) string {
	t.Helper()
	ensure(t)
	return db.dsn
}

func Pool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	ensure(t)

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
	cfg.ConnConfig.RuntimeParams["search_path"] = schema + ", " + extensionsSchema

	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatalf("testdb: create pool: %v", err)
	}
	t.Cleanup(pool.Close)

	for _, m := range db.ddl {
		if _, err := pool.Exec(ctx, m.sql); err != nil {
			t.Fatalf("testdb: apply migration %s: %v", m.name, err)
		}
	}
	return pool
}

// Walks up the file tree until go.mod is found, then returns the schema
// migrations under it in apply order (grant files excluded)
func migrationPaths() ([]string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return nil, err
	}

	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			break
		}

		parent := filepath.Dir(dir)
		if parent == dir {
			return nil, fmt.Errorf("%s is root, but no go.mod found", dir)
		}
		dir = parent
	}

	matches, err := filepath.Glob(filepath.Join(dir, migrationGlob))
	if err != nil {
		return nil, err
	}

	var paths []string
	for _, m := range matches {
		if !strings.HasSuffix(m, grantsSuffix) {
			paths = append(paths, m)
		}
	}
	if len(paths) == 0 {
		return nil, fmt.Errorf("no migrations match %s", migrationGlob)
	}

	// timestamp prefixes make lexical order the apply order
	sort.Strings(paths)
	return paths, nil
}
