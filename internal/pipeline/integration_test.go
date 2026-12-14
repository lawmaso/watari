package pipeline

// Integration tests: the real runner, the real store and a real Postgres (via
// testdb), with only the scraper faked
//
// These do NOT use synctest. pgxpool's internals (sync.WaitGroup, network I/O)
// cannot live inside a synctest bubble; opening a connection inside one is a
// fatal error. Retry and timing behaviour is covered by the synctest unit tests in
// runner_test.go; these tests only check what lands in the database
//
// Run is synchronous, so the tests call it and then inspect the database; they
// run on real time with millisecond backoffs

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"watari/internal/backoff"
	"watari/internal/models"
	"watari/internal/scraper"
	"watari/internal/store"
	"watari/internal/testdb"
)

func TestMain(m *testing.M) { os.Exit(testdb.Run(m)) }

// Real time, so keep backoffs tiny
var integrationConfig = Config{
	Backoff: backoff.Policy{
		Initial:     time.Millisecond,
		Max:         5 * time.Millisecond,
		Factor:      2,
		MaxAttempts: 3,
	},
}

func integrationJobs(lbs ...models.Leaderboard) Config {
	cfg := integrationConfig
	for _, lb := range lbs {
		cfg.Runs = append(cfg.Runs, Run{Leaderboard: lb, Timeout: 5 * time.Second})
	}
	return cfg
}

// eventTimeout is a safety net for a hung runner, not a synchronization tool;
// passing tests never come close to it
const eventTimeout = 30 * time.Second

func runIntegration(t *testing.T, pool *pgxpool.Pool, sc Scraper, lbs ...models.Leaderboard) error {
	t.Helper()
	return New(sc, store.New(pool), integrationJobs(lbs...), testLog).Run(t.Context())
}

// scrapeUsers returns a scraper that always succeeds with users built for lb
func scrapeUsers(build func(lb models.Leaderboard) []*models.User) *fakeScraper {
	return newFakeScraper(func(_ context.Context, lb models.Leaderboard, _ int) ([]*models.User, *scraper.Stats, error) {
		return build(lb), &scraper.Stats{At: time.Now(), Duration: 250 * time.Millisecond}, nil
	})
}

func user(uid int, username string, rank int) *models.User {
	return &models.User{UID: uid, Username: username, Rank: rank, LastActive: time.Now()}
}

type scrapeRow struct {
	kind                            string
	period                          *time.Time
	scrapeAttempts, persistAttempts int
	entries                         int
}

func loadScrapes(t *testing.T, pool *pgxpool.Pool) map[string]scrapeRow {
	t.Helper()
	rows, err := pool.Query(context.Background(), `
		SELECT s.kind::text, s.period, s.scrape_attempts, s.persist_attempts,
		       (SELECT COUNT(*) FROM scrape_entries e WHERE e.scrape_id = s.scrape_id)
		FROM scrapes s`)
	if err != nil {
		t.Fatalf("query scrapes: %v", err)
	}
	defer rows.Close()

	got := map[string]scrapeRow{}
	for rows.Next() {
		var r scrapeRow
		if err := rows.Scan(&r.kind, &r.period, &r.scrapeAttempts, &r.persistAttempts, &r.entries); err != nil {
			t.Fatalf("scan scrape: %v", err)
		}
		if _, dup := got[r.kind]; dup {
			t.Fatalf("more than one %s scrape row", r.kind)
		}
		got[r.kind] = r
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("iterate scrapes: %v", err)
	}
	return got
}

type failureRow struct {
	kind, stage                     string
	scrapeAttempts, persistAttempts int
	message                         string
}

func loadFailures(t *testing.T, pool *pgxpool.Pool) []failureRow {
	t.Helper()
	rows, err := pool.Query(context.Background(),
		`SELECT kind::text, stage::text, scrape_attempts, persist_attempts, error FROM scrape_failures`)
	if err != nil {
		t.Fatalf("query scrape_failures: %v", err)
	}
	defer rows.Close()

	var got []failureRow
	for rows.Next() {
		var r failureRow
		if err := rows.Scan(&r.kind, &r.stage, &r.scrapeAttempts, &r.persistAttempts, &r.message); err != nil {
			t.Fatalf("scan scrape_failure: %v", err)
		}
		got = append(got, r)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("iterate scrape_failures: %v", err)
	}
	return got
}

func countTable(t *testing.T, pool *pgxpool.Pool, table string) int {
	t.Helper()
	var n int
	if err := pool.QueryRow(context.Background(), "SELECT COUNT(*) FROM "+table).Scan(&n); err != nil {
		t.Fatalf("count %s: %v", table, err)
	}
	return n
}

// failFirstEntriesCopy makes the first statement that inserts into
// scrape_entries raise, and every later one succeed. Sequences are not
// transactional, so the counter survives the rollback of the failed attempt
func failFirstEntriesCopy(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()
	_, err := pool.Exec(context.Background(), `
		CREATE SEQUENCE entries_copy_calls;

		CREATE FUNCTION fail_first_entries_copy() RETURNS trigger LANGUAGE plpgsql AS $$
		BEGIN
			IF nextval('entries_copy_calls') = 1 THEN
				RAISE EXCEPTION 'injected transient failure';
			END IF;
			RETURN NULL;
		END $$;

		CREATE TRIGGER fail_first_entries_copy
			BEFORE INSERT ON scrape_entries
			FOR EACH STATEMENT EXECUTE FUNCTION fail_first_entries_copy();`)
	if err != nil {
		t.Fatalf("install fail-once trigger: %v", err)
	}
}

func TestIntegration_RunPersistsEveryLeaderboard(t *testing.T) {
	t.Parallel()
	pool := testdb.Pool(t)

	sc := scrapeUsers(func(lb models.Leaderboard) []*models.User {
		if lb == models.MonthlyLeaderboard {
			return []*models.User{user(1, "alice", 1), user(2, "bob", 2)}
		}
		return []*models.User{user(2, "bob", 1), user(3, "carol", 2), user(4, "dave", 3)}
	})

	if err := runIntegration(t, pool, sc, models.MonthlyLeaderboard, models.GlobalLeaderboard); err != nil {
		t.Fatalf("Run = %v, want nil", err)
	}

	scrapes := loadScrapes(t, pool)
	if len(scrapes) != 2 {
		t.Fatalf("got %d scrape rows, want 2: %+v", len(scrapes), scrapes)
	}

	monthly, global := scrapes["monthly"], scrapes["global"]
	if monthly.entries != 2 || global.entries != 3 {
		t.Errorf("entries = monthly %d, global %d, want 2 and 3", monthly.entries, global.entries)
	}
	if monthly.period == nil || monthly.period.Day() != 1 {
		t.Errorf("monthly period = %v, want first of a month", monthly.period)
	}
	if global.period != nil {
		t.Errorf("global period = %v, want NULL", *global.period)
	}
	for kind, s := range scrapes {
		if s.scrapeAttempts != 1 || s.persistAttempts != 1 {
			t.Errorf("%s attempts = {%d %d}, want {1 1}", kind, s.scrapeAttempts, s.persistAttempts)
		}
	}

	// bob is on both leaderboards but is one user
	if n := countTable(t, pool, "users"); n != 4 {
		t.Errorf("users = %d, want 4", n)
	}
	if f := loadFailures(t, pool); len(f) != 0 {
		t.Errorf("failures = %+v, want none", f)
	}
}

func TestIntegration_TransientPersistFailureRetriesCleanly(t *testing.T) {
	t.Parallel()
	pool := testdb.Pool(t)
	failFirstEntriesCopy(t, pool)

	sc := scrapeUsers(func(models.Leaderboard) []*models.User {
		return []*models.User{user(1, "alice", 1), user(2, "bob", 2)}
	})

	// persist attempt 1 hits the injected failure, attempt 2 succeeds
	if err := runIntegration(t, pool, sc, models.MonthlyLeaderboard); err != nil {
		t.Fatalf("Run = %v, want nil", err)
	}

	// attempt 1 inserted a scrape row before failing; if the rollback did not
	// happen there would be two rows, one of them with no entries
	scrapes := loadScrapes(t, pool)
	if len(scrapes) != 1 {
		t.Fatalf("got %d scrape rows, want 1: %+v", len(scrapes), scrapes)
	}
	if s := scrapes["monthly"]; s.scrapeAttempts != 1 || s.persistAttempts != 2 || s.entries != 2 {
		t.Errorf("scrape = %+v, want attempts {1 2} with 2 entries", s)
	}
	if f := loadFailures(t, pool); len(f) != 0 {
		t.Errorf("failures = %+v, want none", f)
	}
}

func TestIntegration_PersistGivesUpRecordsFailure(t *testing.T) {
	t.Parallel()
	pool := testdb.Pool(t)

	// rank 0 violates scrape_entries CHECK (rank > 0) on every attempt
	sc := scrapeUsers(func(models.Leaderboard) []*models.User {
		return []*models.User{user(1, "alice", 1), user(2, "bob", 0)}
	})

	if err := runIntegration(t, pool, sc, models.GlobalLeaderboard); err == nil {
		t.Fatal("Run = nil, want the persist error")
	}

	f := loadFailures(t, pool)
	if len(f) != 1 {
		t.Fatalf("failures = %+v, want 1", f)
	}
	want := failureRow{kind: "global", stage: "persist", scrapeAttempts: 1, persistAttempts: integrationConfig.Backoff.MaxAttempts}
	if got := f[0]; got.kind != want.kind || got.stage != want.stage ||
		got.scrapeAttempts != want.scrapeAttempts || got.persistAttempts != want.persistAttempts {
		t.Errorf("failure = %+v, want %+v", got, want)
	}
	if msg := f[0].message; !strings.Contains(msg, "gave up after 3 attempts") || !strings.Contains(msg, "copy entries") {
		t.Errorf("failure message = %q, want the give-up and copy errors", msg)
	}

	// every attempt rolled back, including the users it upserted
	for _, table := range []string{"scrapes", "users", "scrape_entries"} {
		if n := countTable(t, pool, table); n != 0 {
			t.Errorf("%s rows = %d, want 0", table, n)
		}
	}
}

func TestIntegration_ScrapeGivesUpRecordsFailure(t *testing.T) {
	t.Parallel()
	pool := testdb.Pool(t)

	sc := newFakeScraper(func(context.Context, models.Leaderboard, int) ([]*models.User, *scraper.Stats, error) {
		return nil, nil, testErr
	})

	if err := runIntegration(t, pool, sc, models.MonthlyLeaderboard); !errors.Is(err, testErr) {
		t.Fatalf("Run = %v, want %v", err, testErr)
	}

	f := loadFailures(t, pool)
	if len(f) != 1 {
		t.Fatalf("failures = %+v, want 1", f)
	}
	if got := f[0]; got.stage != "scrape" || got.scrapeAttempts != 3 || got.persistAttempts != 0 ||
		!strings.Contains(got.message, testErr.Error()) {
		t.Errorf("failure = %+v, want a scrape failure with attempts {3 0} caused by %v", got, testErr)
	}
	if n := countTable(t, pool, "scrapes"); n != 0 {
		t.Errorf("scrapes = %d, want 0", n)
	}
}

func TestIntegration_ShutdownMidScrapeStillRecordsFailure(t *testing.T) {
	t.Parallel()
	pool := testdb.Pool(t)

	// signal once the scrape is in flight, so the stop below really lands mid-scrape
	started := make(chan struct{})
	sc := newFakeScraper(func(ctx context.Context, lb models.Leaderboard, n int) ([]*models.User, *scraper.Stats, error) {
		close(started)
		return scrapeHang(ctx, lb, n)
	})

	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan error, 1)
	go func() {
		done <- New(sc, store.New(pool), integrationJobs(models.MonthlyLeaderboard), testLog).Run(ctx)
	}()

	select {
	case <-started:
	case <-time.After(eventTimeout):
		t.Fatal("scrape never started")
	}

	// Run only returns after RunJob -> persistFailure finishes, so by the time
	// it returns the failure write has completed even though ctx was cancelled
	cancel()
	if err := <-done; !errors.Is(err, context.Canceled) {
		t.Fatalf("Run = %v, want context.Canceled", err)
	}

	f := loadFailures(t, pool)
	if len(f) != 1 || f[0].stage != "scrape" || !strings.Contains(f[0].message, context.Canceled.Error()) {
		t.Errorf("failures = %+v, want one scrape failure caused by %v", f, context.Canceled)
	}
}
