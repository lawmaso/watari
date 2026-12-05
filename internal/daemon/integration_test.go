package daemon

// Integration tests: the real daemon, the real store and a real Postgres (via
// testdb), with only the scraper faked
//
// These do NOT use synctest. pgxpool's internals (sync.WaitGroup, network I/O)
// cannot live inside a synctest bubble; opening a connection inside one is a
// fatal error. Timing and scheduling are covered by the synctest unit tests in
// daemon_test.go; these tests only check what lands in the database
//
// Without a fake clock, the tests never sleep or poll. They run on real time
// with millisecond backoffs and an interval long enough that only the first
// cycle runs, and they wait on events emitted by spyStore

import (
	"context"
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

// Real time, so keep backoffs tiny and the interval long enough that a second
// cycle never starts during a test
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
		cfg.Jobs = append(cfg.Jobs, Job{Leaderboard: lb, Interval: time.Hour, Timeout: 5 * time.Second})
	}
	return cfg
}

// eventTimeout is a safety net for a hung daemon, not a synchronization tool;
// passing tests never come close to it
const eventTimeout = 30 * time.Second

// storeEvent records that a Store call returned
type storeEvent struct {
	op  string // "persist" or "failure"
	err error
}

// spyStore wraps the real store and emits an event after every call returns,
// so a test can wait for exactly the writes it expects instead of sleeping
type spyStore struct {
	inner  *store.Store
	events chan storeEvent
}

func newSpyStore(pool *pgxpool.Pool) *spyStore {
	return &spyStore{inner: store.New(pool), events: make(chan storeEvent, 64)}
}

func (s *spyStore) PersistScrape(
	ctx context.Context,
	lb models.Leaderboard,
	users []*models.User,
	stats *scraper.Stats,
	attempts store.Attempts,
) error {
	err := s.inner.PersistScrape(ctx, lb, users, stats, attempts)
	s.events <- storeEvent{"persist", err}
	return err
}

func (s *spyStore) PersistScrapeFailure(
	ctx context.Context,
	lb models.Leaderboard,
	stage string,
	attempts store.Attempts,
	cause error,
) error {
	err := s.inner.PersistScrapeFailure(ctx, lb, stage, attempts, cause)
	s.events <- storeEvent{"failure", err}
	return err
}

// waitFor blocks until n events of the given op have been seen and returns
// them; events for other ops are skipped
func (s *spyStore) waitFor(t *testing.T, op string, n int) []storeEvent {
	t.Helper()
	var got []storeEvent
	deadline := time.After(eventTimeout)
	for len(got) < n {
		select {
		case ev := <-s.events:
			if ev.op == op {
				got = append(got, ev)
			}
		case <-deadline:
			t.Fatalf("saw %d %q events after %v, want %d", len(got), op, eventTimeout, n)
		}
	}
	return got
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

func TestIntegration_CyclePersistsEveryLeaderboard(t *testing.T) {
	t.Parallel()
	pool := testdb.Pool(t)
	st := newSpyStore(pool)

	sc := scrapeUsers(func(lb models.Leaderboard) []*models.User {
		if lb == models.MonthlyLeaderboard {
			return []*models.User{user(1, "alice", 1), user(2, "bob", 2)}
		}
		return []*models.User{user(2, "bob", 1), user(3, "carol", 2), user(4, "dave", 3)}
	})

	stop := startDaemon(sc, st, integrationJobs(models.MonthlyLeaderboard, models.GlobalLeaderboard))
	for _, ev := range st.waitFor(t, "persist", 2) {
		if ev.err != nil {
			t.Errorf("PersistScrape = %v, want nil", ev.err)
		}
	}
	mustStop(t, stop)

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
	st := newSpyStore(pool)

	sc := scrapeUsers(func(models.Leaderboard) []*models.User {
		return []*models.User{user(1, "alice", 1), user(2, "bob", 2)}
	})

	stop := startDaemon(sc, st, integrationJobs(models.MonthlyLeaderboard))
	evs := st.waitFor(t, "persist", 2)
	mustStop(t, stop)

	if evs[0].err == nil || !strings.Contains(evs[0].err.Error(), "injected transient failure") {
		t.Errorf("first PersistScrape = %v, want the injected failure", evs[0].err)
	}
	if evs[1].err != nil {
		t.Errorf("second PersistScrape = %v, want nil", evs[1].err)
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
	st := newSpyStore(pool)

	// rank 0 violates scrape_entries CHECK (rank > 0) on every attempt
	sc := scrapeUsers(func(models.Leaderboard) []*models.User {
		return []*models.User{user(1, "alice", 1), user(2, "bob", 0)}
	})

	stop := startDaemon(sc, st, integrationJobs(models.GlobalLeaderboard))
	if ev := st.waitFor(t, "failure", 1)[0]; ev.err != nil {
		t.Fatalf("PersistScrapeFailure = %v, want nil", ev.err)
	}
	mustStop(t, stop)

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
	st := newSpyStore(pool)

	sc := newFakeScraper(func(context.Context, models.Leaderboard, int) ([]*models.User, *scraper.Stats, error) {
		return nil, nil, testErr
	})

	stop := startDaemon(sc, st, integrationJobs(models.MonthlyLeaderboard))
	st.waitFor(t, "failure", 1)
	mustStop(t, stop)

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
	st := newSpyStore(pool)

	// signal once the scrape is in flight, so the stop below really lands mid-scrape
	started := make(chan struct{})
	sc := newFakeScraper(func(ctx context.Context, lb models.Leaderboard, n int) ([]*models.User, *scraper.Stats, error) {
		close(started)
		return scrapeHang(ctx, lb, n)
	})

	stop := startDaemon(sc, st, integrationJobs(models.MonthlyLeaderboard))
	select {
	case <-started:
	case <-time.After(eventTimeout):
		t.Fatal("scrape never started")
	}

	// Run only returns after cycle -> persistFailure finishes, so by the time
	// stop returns the failure write has completed even though ctx was cancelled
	mustStop(t, stop)

	if ev := st.waitFor(t, "failure", 1)[0]; ev.err != nil {
		t.Fatalf("PersistScrapeFailure after shutdown = %v, want nil (it should use a detached ctx)", ev.err)
	}

	f := loadFailures(t, pool)
	if len(f) != 1 || f[0].stage != "scrape" || !strings.Contains(f[0].message, context.Canceled.Error()) {
		t.Errorf("failures = %+v, want one scrape failure caused by %v", f, context.Canceled)
	}
}
