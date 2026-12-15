package daemon

// Integration tests: the daemon scheduling the real pipeline runner, backed by
// the real store and a real Postgres (via testdb), with a fake scraper
//
// NOTE: pgxpool cannot live inside a synctest bubble, we must use real-time
// Schedule timing is covered by the synctest tests in daemon_test.go; these
// tests check what runs persist to the database

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"watari/internal/backoff"
	"watari/internal/models"
	"watari/internal/pipeline"
	"watari/internal/scraper"
	"watari/internal/store"
	"watari/internal/testdb"
)

func TestMain(m *testing.M) { os.Exit(testdb.Run(m)) }

const (
	tick = 20 * time.Millisecond

	// Safety net for a hung daemon, not a synchronization tool; passing tests
	// never come close to it
	eventTimeout = 30 * time.Second
)

var errScrape = errors.New("scrape failed")

type scrapeFunc func(ctx context.Context, lb models.Leaderboard, call int) ([]*models.User, error)

// Counts calls per leaderboard and delegates to fn
type fakeScraper struct {
	mu    sync.Mutex
	calls map[models.Leaderboard]int
	fn    scrapeFunc
}

func newFakeScraper(fn scrapeFunc) *fakeScraper {
	return &fakeScraper{calls: make(map[models.Leaderboard]int), fn: fn}
}

func (f *fakeScraper) ScrapeUsers(ctx context.Context, lb models.Leaderboard) ([]*models.User, *scraper.Stats, error) {
	f.mu.Lock()
	f.calls[lb]++
	call := f.calls[lb]
	f.mu.Unlock()

	start := time.Now()
	users, err := f.fn(ctx, lb, call)
	if err != nil {
		return nil, nil, err
	}
	return users, &scraper.Stats{At: start, Duration: time.Since(start)}, nil
}

func user(uid int, username string, rank int) *models.User {
	return &models.User{UID: uid, Username: username, Rank: rank, LastActive: time.Now()}
}

func someUsers(context.Context, models.Leaderboard, int) ([]*models.User, error) {
	return []*models.User{user(1, "alice", 1), user(2, "bob", 2)}, nil
}

// One attempt per stage, so each daemon tick maps to exactly one scrape call
func newRunner(pool *pgxpool.Pool, sc pipeline.Scraper) *pipeline.Runner {
	cfg := pipeline.Config{
		Backoff: backoff.Policy{
			Initial:     time.Millisecond,
			Max:         time.Millisecond,
			Factor:      2,
			MaxAttempts: 1,
		},
	}
	return pipeline.New(sc, store.New(pool), cfg, slog.New(slog.DiscardHandler))
}

func intTask(lb models.Leaderboard) Task {
	return Task{
		Run:      pipeline.Run{Leaderboard: lb, Timeout: 5 * time.Second},
		Interval: tick,
	}
}

// Runs the daemon until cond holds, then cancels it and returns Run's error
func runUntil(t *testing.T, ex Executor, tasks []Task, cond func() bool) error {
	t.Helper()

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	done := startDaemon(ctx, ex, tasks)

	deadline := time.After(eventTimeout)
	for !cond() {
		select {
		case err := <-done:
			t.Fatalf("daemon exited early: %v", err)
		case <-deadline:
			cancel()
			<-done
			t.Fatal("condition never held")
		case <-time.After(5 * time.Millisecond):
		}
	}

	cancel()
	select {
	case err := <-done:
		return err
	case <-time.After(eventTimeout):
		t.Fatal("daemon did not stop after cancel")
		return nil
	}
}

// Counts rows in table per leaderboard kind, optionally filtered by where
func countByKind(t *testing.T, pool *pgxpool.Pool, table, where string) map[string]int {
	t.Helper()
	sql := "SELECT kind::text, COUNT(*) FROM " + table
	if where != "" {
		sql += " WHERE " + where
	}
	sql += " GROUP BY kind"

	rows, err := pool.Query(context.Background(), sql)
	if err != nil {
		t.Fatalf("count %s: %v", table, err)
	}
	defer rows.Close()

	got := map[string]int{}
	for rows.Next() {
		var kind string
		var n int
		if err := rows.Scan(&kind, &n); err != nil {
			t.Fatalf("scan %s count: %v", table, err)
		}
		got[kind] = n
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("iterate %s counts: %v", table, err)
	}
	return got
}

type failureRow struct {
	kind, stage, message string
}

func loadFailures(t *testing.T, pool *pgxpool.Pool) []failureRow {
	t.Helper()
	rows, err := pool.Query(context.Background(),
		`SELECT kind::text, stage::text, error FROM scrape_failures ORDER BY failure_id`)
	if err != nil {
		t.Fatalf("query scrape_failures: %v", err)
	}
	defer rows.Close()

	var got []failureRow
	for rows.Next() {
		var r failureRow
		if err := rows.Scan(&r.kind, &r.stage, &r.message); err != nil {
			t.Fatalf("scan scrape_failure: %v", err)
		}
		got = append(got, r)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("iterate scrape_failures: %v", err)
	}
	return got
}

// Drops failures caused by the test's own shutdown, which may cancel a run
// that happened to be in flight
func withoutShutdown(failures []failureRow) []failureRow {
	var out []failureRow
	for _, f := range failures {
		if !strings.Contains(f.message, context.Canceled.Error()) {
			out = append(out, f)
		}
	}
	return out
}

func countTable(t *testing.T, pool *pgxpool.Pool, table string) int {
	t.Helper()
	var n int
	if err := pool.QueryRow(context.Background(), "SELECT COUNT(*) FROM "+table).Scan(&n); err != nil {
		t.Fatalf("count %s: %v", table, err)
	}
	return n
}

func TestIntegration_PersistsEveryTickForEveryTask(t *testing.T) {
	t.Parallel()
	pool := testdb.Pool(t)
	sc := newFakeScraper(someUsers)

	const want = 3
	err := runUntil(t, newRunner(pool, sc), []Task{
		intTask(models.MonthlyLeaderboard),
		intTask(models.GlobalLeaderboard),
	}, func() bool {
		n := countByKind(t, pool, "scrapes", "")
		return n["monthly"] >= want && n["global"] >= want
	})
	if !errors.Is(err, context.Canceled) {
		t.Errorf("Run = %v, want %v", err, context.Canceled)
	}

	// every scrape row is complete, and repeated runs reuse the same users
	if n := countTable(t, pool, "scrape_entries"); n != 2*countTable(t, pool, "scrapes") {
		t.Errorf("scrape_entries = %d, want 2 per scrape", n)
	}
	if n := countTable(t, pool, "users"); n != 2 {
		t.Errorf("users = %d, want 2", n)
	}
	if f := withoutShutdown(loadFailures(t, pool)); len(f) != 0 {
		t.Errorf("failures = %+v, want none", f)
	}
}

func TestIntegration_FailingTaskDoesNotStopOthers(t *testing.T) {
	t.Parallel()
	pool := testdb.Pool(t)
	sc := newFakeScraper(func(ctx context.Context, lb models.Leaderboard, call int) ([]*models.User, error) {
		if lb == models.GlobalLeaderboard {
			return nil, errScrape
		}
		return someUsers(ctx, lb, call)
	})

	const want = 3
	err := runUntil(t, newRunner(pool, sc), []Task{
		intTask(models.MonthlyLeaderboard),
		intTask(models.GlobalLeaderboard),
	}, func() bool {
		return countByKind(t, pool, "scrapes", "")["monthly"] >= want &&
			countByKind(t, pool, "scrape_failures", "")["global"] >= want
	})
	if !errors.Is(err, context.Canceled) {
		t.Errorf("Run = %v, want %v", err, context.Canceled)
	}

	if n := countByKind(t, pool, "scrapes", ""); n["global"] != 0 {
		t.Errorf("global scrapes = %d, want 0", n["global"])
	}
	for _, f := range withoutShutdown(loadFailures(t, pool)) {
		if f.kind != "global" || f.stage != "scrape" || !strings.Contains(f.message, errScrape.Error()) {
			t.Errorf("failure = %+v, want a scrape failure caused by %v", f, errScrape)
		}
	}
}

func TestIntegration_RecoversAfterFailedRuns(t *testing.T) {
	t.Parallel()
	pool := testdb.Pool(t)

	const failing = 2
	sc := newFakeScraper(func(ctx context.Context, lb models.Leaderboard, call int) ([]*models.User, error) {
		if call <= failing {
			return nil, errScrape
		}
		return someUsers(ctx, lb, call)
	})

	err := runUntil(t, newRunner(pool, sc), []Task{intTask(models.MonthlyLeaderboard)}, func() bool {
		return countTable(t, pool, "scrapes") >= 2
	})
	if !errors.Is(err, context.Canceled) {
		t.Errorf("Run = %v, want %v", err, context.Canceled)
	}

	f := withoutShutdown(loadFailures(t, pool))
	if len(f) != failing {
		t.Fatalf("failures = %+v, want %d", f, failing)
	}
	for _, r := range f {
		if r.kind != "monthly" || r.stage != "scrape" || !strings.Contains(r.message, errScrape.Error()) {
			t.Errorf("failure = %+v, want a monthly scrape failure caused by %v", r, errScrape)
		}
	}
}

func TestIntegration_ShutdownMidScrapeRecordsFailure(t *testing.T) {
	t.Parallel()
	pool := testdb.Pool(t)

	started := make(chan struct{})
	var once sync.Once
	sc := newFakeScraper(func(ctx context.Context, _ models.Leaderboard, _ int) ([]*models.User, error) {
		once.Do(func() { close(started) })
		<-ctx.Done()
		return nil, ctx.Err()
	})

	ctx, cancel := context.WithCancel(t.Context())
	done := startDaemon(ctx, newRunner(pool, sc), []Task{intTask(models.GlobalLeaderboard)})

	select {
	case <-started:
	case <-time.After(eventTimeout):
		t.Fatal("scrape never started")
	}

	// Run waits for the in-flight Execute, which records the failure on a
	// detached ctx, so the row is there once Run returns
	cancel()
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Errorf("Run = %v, want %v", err, context.Canceled)
		}
	case <-time.After(eventTimeout):
		t.Fatal("daemon did not stop after cancel")
	}

	f := loadFailures(t, pool)
	if len(f) != 1 || f[0].kind != "global" || f[0].stage != "scrape" ||
		!strings.Contains(f[0].message, context.Canceled.Error()) {
		t.Errorf("failures = %+v, want one global scrape failure caused by %v", f, context.Canceled)
	}
	if n := countTable(t, pool, "scrapes"); n != 0 {
		t.Errorf("scrapes = %d, want 0", n)
	}
}

func TestIntegration_TasksBuiltFromConfigRunAgainstDB(t *testing.T) {
	t.Parallel()
	pool := testdb.Pool(t)
	sc := newFakeScraper(someUsers)

	tasks, err := Tasks(pipeline.DefaultConfig().Runs, map[models.Leaderboard]time.Duration{
		models.MonthlyLeaderboard: minInterval,
		models.GlobalLeaderboard:  time.Hour,
	})
	if err != nil {
		t.Fatalf("Tasks = %v, want nil", err)
	}

	// Intervals are long, so only the immediate first run of each task lands
	err = runUntil(t, newRunner(pool, sc), tasks, func() bool {
		n := countByKind(t, pool, "scrapes", "")
		return n["monthly"] == 1 && n["global"] == 1
	})
	if !errors.Is(err, context.Canceled) {
		t.Errorf("Run = %v, want %v", err, context.Canceled)
	}
	if n := countTable(t, pool, "scrapes"); n != 2 {
		t.Errorf("scrapes = %d, want 2", n)
	}
	if f := loadFailures(t, pool); len(f) != 0 {
		t.Errorf("failures = %+v, want none", f)
	}
}
