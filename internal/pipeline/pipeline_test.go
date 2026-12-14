package pipeline

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"watari/internal/backoff"
	"watari/internal/models"
	"watari/internal/scraper"
	"watari/internal/store"
)

var (
	testErr = errors.New("testErr")
	testLog = slog.New(slog.DiscardHandler)
)

type scrapeFunc func(
	ctx context.Context,
	lb models.Leaderboard,
	n int,
) ([]*models.User, *scraper.Stats, error)

type fakeScraper struct {
	mu    sync.Mutex
	calls map[models.Leaderboard]int // calls[lb] = number of scrape attempts for lb
	fn    scrapeFunc
}

func (f *fakeScraper) ScrapeUsers(
	ctx context.Context,
	lb models.Leaderboard,
) ([]*models.User, *scraper.Stats, error) {
	f.mu.Lock()
	f.calls[lb]++

	n := f.calls[lb]
	f.mu.Unlock()

	return f.fn(ctx, lb, n)
}

// Returns the current number of scrape calls made by the fake scraper
func (f *fakeScraper) Calls(lb models.Leaderboard) int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.calls[lb]
}

// A scrape that is ok
func scrapeOk(_ context.Context, lb models.Leaderboard, n int) ([]*models.User, *scraper.Stats, error) {
	users := []*models.User{{
		Rank:     1,
		UID:      n,
		Username: lb.DBKind(),
	}}
	stats := &scraper.Stats{At: time.Now()}
	return users, stats, nil
}

// A scrape that hangs
func scrapeHang(ctx context.Context, _ models.Leaderboard, _ int) ([]*models.User, *scraper.Stats, error) {
	<-ctx.Done()
	return nil, nil, ctx.Err()
}

func newFakeScraper(fn scrapeFunc) *fakeScraper {
	return &fakeScraper{
		calls: map[models.Leaderboard]int{},
		fn:    fn,
	}
}

// A successful persist in the store
type save struct {
	lb       models.Leaderboard
	users    []*models.User
	attempts store.Attempts
}

// A failed persist in the store
type fail struct {
	lb       models.Leaderboard
	stage    string
	attempts store.Attempts
	cause    error
	at       time.Time
}

type fakeStore struct {
	mu        sync.Mutex
	persistFn func(n int) error // nil err means the persist succeeded
	calls     int
	saves     []save
	fails     []fail
}

func (f *fakeStore) PersistScrape(
	_ context.Context,
	lb models.Leaderboard,
	users []*models.User,
	_ *scraper.Stats,
	attempts store.Attempts,
) error {
	f.mu.Lock()
	defer f.mu.Unlock()

	f.calls++
	if f.persistFn != nil {
		if err := f.persistFn(f.calls); err != nil {
			return err
		}
	}

	f.saves = append(f.saves, save{lb, users, attempts})
	return nil
}

func (f *fakeStore) PersistScrapeFailure(
	ctx context.Context,
	lb models.Leaderboard,
	stage string,
	attempts store.Attempts,
	cause error,
) error {
	f.mu.Lock()
	defer f.mu.Unlock()

	f.fails = append(f.fails, fail{lb, stage, attempts, cause, time.Now()})
	return nil
}

func (f *fakeStore) Saved() []save {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]save(nil), f.saves...)
}

func (f *fakeStore) Fails() []fail {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]fail(nil), f.fails...)
}

var (
	monthlyJob = Run{Leaderboard: models.MonthlyLeaderboard, Timeout: 30 * time.Second}
	globalJob  = Run{Leaderboard: models.GlobalLeaderboard, Timeout: 1 * time.Minute}
)

var testBackoff = backoff.Policy{
	Initial:     1 * time.Second,
	Factor:      2,
	Max:         10 * time.Second,
	MaxAttempts: 3,
}

func testConfig(testJobs ...Run) Config {
	return Config{
		Runs:    testJobs,
		Backoff: testBackoff,
	}
}

func run(t *testing.T, sc Scraper, st Store, cfg Config) error {
	t.Helper()
	return New(sc, st, cfg, testLog).Run(t.Context())
}

func TestRun_PersistsEveryJob(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		sc, st := newFakeScraper(scrapeOk), &fakeStore{}

		if err := run(t, sc, st, testConfig(monthlyJob, globalJob)); err != nil {
			t.Fatalf("Run = %v, want nil", err)
		}

		saved := st.Saved()
		if n := len(saved); n != 2 {
			t.Fatalf("saved %d scrapes, want 2", n)
		}
		for _, s := range saved {
			if s.attempts != (store.Attempts{Scrape: 1, Persist: 1}) {
				t.Errorf("%v attempts = %+v, want {1 1}", s.lb, s.attempts)
			}
			if len(s.users) != 1 || s.users[0].Username != s.lb.DBKind() {
				t.Errorf("%v users = %+v, want exactly what the scraper returned", s.lb, s.users)
			}
		}

		// one-shot: each leaderboard is scraped exactly once
		for _, lb := range []models.Leaderboard{models.MonthlyLeaderboard, models.GlobalLeaderboard} {
			if n := sc.Calls(lb); n != 1 {
				t.Errorf("%v scrape calls = %d, want 1", lb, n)
			}
		}
	})
}

func TestRun_FailingJobDoesNotBlockOthers(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		sc := newFakeScraper(func(ctx context.Context, lb models.Leaderboard, n int) ([]*models.User, *scraper.Stats, error) {
			if lb == models.GlobalLeaderboard {
				return scrapeHang(ctx, lb, n) // every attempt hits its timeout
			}
			return scrapeOk(ctx, lb, n)
		})
		st := &fakeStore{}

		err := run(t, sc, st, testConfig(monthlyJob, globalJob))
		if !errors.Is(err, context.DeadlineExceeded) || !strings.Contains(err.Error(), "global:") {
			t.Fatalf("Run = %v, want a global deadline error", err)
		}
		if strings.Contains(err.Error(), "monthly") {
			t.Errorf("Run = %v, want no monthly error", err)
		}

		saved := st.Saved()
		if len(saved) != 1 || saved[0].lb != models.MonthlyLeaderboard {
			t.Errorf("saved = %+v, want one monthly scrape", saved)
		}
		if f := st.Fails(); len(f) != 1 || f[0].lb != models.GlobalLeaderboard {
			t.Errorf("fails = %+v, want one global failure", f)
		}
	})
}

func TestRun_ScrapeRetriesThenSucceeds(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		sc := newFakeScraper(func(ctx context.Context, lb models.Leaderboard, n int) ([]*models.User, *scraper.Stats, error) {
			if n < 3 {
				return nil, nil, testErr
			}
			return scrapeOk(ctx, lb, n)
		})
		st := &fakeStore{}

		if err := run(t, sc, st, testConfig(monthlyJob)); err != nil {
			t.Fatalf("Run = %v, want nil", err)
		}

		saved := st.Saved()
		if n := len(saved); n != 1 {
			t.Fatalf("saved %d scrapes, want 1", n)
		}

		wantedAttempts := store.Attempts{Scrape: 3, Persist: 1}
		if att := saved[0].attempts; att != wantedAttempts {
			t.Errorf("attempts = %+v, want %+v", att, wantedAttempts)
		}

		if f := st.Fails(); len(f) != 0 {
			t.Errorf("fails = %+v, want none", f)
		}
	})
}

func TestRun_ScrapeGivesUpRecordsFailure(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		sc := newFakeScraper(func(ctx context.Context, lb models.Leaderboard, n int) ([]*models.User, *scraper.Stats, error) {
			return nil, nil, testErr
		})
		st := &fakeStore{}

		err := run(t, sc, st, testConfig(monthlyJob))
		if !errors.Is(err, testErr) {
			t.Fatalf("Run = %v, want %v", err, testErr)
		}

		f := st.Fails()
		if nFails := len(f); nFails != 1 {
			t.Fatalf("got %d fails, want 1", nFails)
		}

		wantedAttempts := store.Attempts{Scrape: testBackoff.MaxAttempts}
		if f[0].stage != "scrape" || f[0].attempts != wantedAttempts || !errors.Is(f[0].cause, testErr) {
			t.Errorf("fail = %+v, want a scrape failure with attempts %+v", f[0], wantedAttempts)
		}

		if len(st.Saved()) != 0 {
			t.Errorf("persisted a scrape that failed")
		}
	})
}

func TestRun_RetriesPersistWithoutRescraping(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		sc := newFakeScraper(scrapeOk)
		st := &fakeStore{
			persistFn: func(n int) error {
				if n <= 1 {
					return testErr
				}
				return nil
			},
		}

		if err := run(t, sc, st, testConfig(monthlyJob)); err != nil {
			t.Fatalf("Run = %v, want nil", err)
		}

		if n := sc.Calls(models.MonthlyLeaderboard); n != 1 {
			t.Errorf("scrape calls = %d, want 1", n)
		}

		saved := st.Saved()
		wantedAttempts := store.Attempts{Scrape: 1, Persist: 2}
		if len(saved) != 1 || saved[0].attempts != wantedAttempts {
			t.Errorf("saved = %+v, want one save with attempts %+v", saved, wantedAttempts)
		}
	})
}

func TestRun_PersistGivesUpRecordsFailure(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		sc := newFakeScraper(scrapeOk)
		st := &fakeStore{persistFn: func(int) error { return testErr }}

		err := run(t, sc, st, testConfig(monthlyJob))
		if !errors.Is(err, testErr) || !strings.HasPrefix(err.Error(), "monthly: persist:") {
			t.Fatalf("Run = %v, want a monthly persist error wrapping %v", err, testErr)
		}

		if n := len(st.Saved()); n != 0 {
			t.Fatalf("saved %d scrapes, want 0", n)
		}

		f := st.Fails()
		if nFails := len(f); nFails != 1 {
			t.Fatalf("got %d fails, want 1", nFails)
		}

		wantedAttempts := store.Attempts{Scrape: 1, Persist: testBackoff.MaxAttempts}
		if f[0].stage != "persist" || f[0].attempts != wantedAttempts {
			t.Errorf("fail = %+v, want a persist failure with attempts %+v", f[0], wantedAttempts)
		}
	})
}

func TestRun_ShutdownMidScrapeRecordsFailure(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		st := &fakeStore{}

		done := make(chan error, 1)
		go func() {
			done <- New(newFakeScraper(scrapeHang), st, testConfig(monthlyJob), testLog).Run(ctx)
		}()
		synctest.Wait() // scrape attempt is in flight

		cancel() // e.g. SIGTERM from the platform
		if err := <-done; !errors.Is(err, context.Canceled) {
			t.Fatalf("Run = %v, want context.Canceled", err)
		}

		// Run only returns after the failure write, which uses a detached ctx
		f := st.Fails()
		if len(f) != 1 || f[0].stage != "scrape" || !errors.Is(f[0].cause, context.Canceled) {
			t.Errorf("fails = %+v, want one scrape failure caused by context.Canceled", f)
		}
	})
}
