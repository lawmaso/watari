package store

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"watari/internal/models"
)

func TestPersistScrape_WithUsers(t *testing.T) {
	t.Parallel()
	st := newTestStore(t)
	ctx := context.Background()

	// out of UID order to exercise underlying sort on UID
	want := []*models.User{fullUser(3, "carol", 1), fullUser(1, "alice", 3), fullUser(2, "bob", 2)}

	if err := st.PersistScrape(ctx, models.GlobalLeaderboard, want, statsAt(t0), oneAttempt); err != nil {
		t.Fatal(err)
	}

	if c := countRows(t, st); c != (rowCounts{scrapes: 1, users: 3, entries: 3}) {
		t.Fatalf("rows = %+v, want 1 scrape, 3 users, 3 entries", c)
	}

	users := loadUsers(t, st)
	entries := loadEntries(t, st, onlyScrapeID(t, st))
	for _, u := range want {
		if users[u.UID].username != u.Username {
			t.Errorf("users[%d].username = %q, want %q", u.UID, users[u.UID].username, u.Username)
		}
		assertSameUser(t, entries[u.UID], u)
	}
}

func TestPersistScrape_ScrapeMetadata(t *testing.T) {
	t.Parallel()
	st := newTestStore(t)
	ctx := context.Background()

	expScrapeAttempts, expPersistAttempts := 3, 2
	attempts := Attempts{
		Scrape:  expScrapeAttempts,
		Persist: expPersistAttempts,
	}
	if err := st.PersistScrape(ctx, models.MonthlyLeaderboard, nil, statsAt(t0), attempts); err != nil {
		t.Fatal(err)
	}

	var scrapeAttempts, persistAttempts, durationMs int
	var connectMs *int32
	var period time.Time

	err := st.pool.QueryRow(ctx,
		`SELECT scrape_attempts, persist_attempts, duration_ms, connect_ms, period FROM scrapes`,
	).Scan(&scrapeAttempts, &persistAttempts, &durationMs, &connectMs, &period)
	if err != nil {
		t.Fatal(err)
	}

	if scrapeAttempts != expScrapeAttempts || persistAttempts != expPersistAttempts {
		t.Errorf(
			"attempts = {%d %d}, want {%d %d}",
			scrapeAttempts, persistAttempts,
			expScrapeAttempts, expPersistAttempts,
		)
	}

	if durationMs != 800 {
		t.Errorf("duration_ms = %d, want 800", durationMs)
	}

	if connectMs == nil || *connectMs != 150 {
		t.Errorf("connect_ms = %d, want 150", *connectMs)
	}

	if period.Day() != 1 || period.Month() != time.April {
		t.Errorf("period = %v, want April 1st", period)
	}
}

func TestPersistScrape_UpdatesUsersAcrossScrapes(t *testing.T) {
	t.Parallel()
	st := newTestStore(t)

	persist(t, st, models.MonthlyLeaderboard, t0, testUser(1, "old_name", 1))
	persist(t, st, models.MonthlyLeaderboard, t0.Add(time.Hour), testUser(1, "new_name", 1))

	if c := countRows(t, st); c != (rowCounts{scrapes: 2, users: 1, entries: 2}) {
		t.Fatalf("rows = %+v, want 2 scrapes, 1 user, 2 entries", c)
	}
	if got := loadUsers(t, st)[1].username; got != "new_name" {
		t.Errorf("username = %q, want new_name", got)
	}
}

func TestPersistScrape_DuplicateUIDs(t *testing.T) {
	t.Parallel()
	st := newTestStore(t)

	dupes := []*models.User{testUser(88, "a", 1), testUser(88, "b", 2)}
	err := st.PersistScrape(context.Background(), models.MonthlyLeaderboard, dupes, statsAt(t0), oneAttempt)
	assertErrContains(t, err, "duplicate uid: 88")

	if c := countRows(t, st); c != (rowCounts{}) {
		t.Errorf("rows after failure = %+v, want none", c)
	}
}

func TestPersistScrape_CancelledContext(t *testing.T) {
	t.Parallel()
	st := newTestStore(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	err := st.PersistScrape(ctx,
		models.MonthlyLeaderboard,
		[]*models.User{testUser(1, "u1", 1)},
		statsAt(t0),
		oneAttempt,
	)
	if err == nil {
		t.Errorf("PersistScrape with a cancelled context succeeded, want err")
	}
}

func TestPersistScrape_InsertScrapeFails(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		attempts Attempts
	}{
		{"scrape_attempts violates CHECK", Attempts{Scrape: 0, Persist: 1}},
		{"persist_attempts violates CHECK", Attempts{Scrape: 1, Persist: 0}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			st := newTestStore(t)

			users := []*models.User{fullUser(1, "alice", 1)}
			err := st.PersistScrape(context.Background(), models.MonthlyLeaderboard, users, statsAt(t0), tt.attempts)

			assertErrContains(t, err, "insert scrape")
			assertPgError(t, err, checkViolation)

			if c := countRows(t, st); c != (rowCounts{}) {
				t.Errorf("rows after failure = %+v, want none", c)
			}
		})
	}
}

func TestPersistScrape_UpsertUsersFails(t *testing.T) {
	t.Parallel()
	st := newTestStore(t)
	rejectUsername(t, st, "mallory")

	users := []*models.User{fullUser(1, "alice", 1), fullUser(2, "mallory", 2)}
	err := st.PersistScrape(context.Background(), models.MonthlyLeaderboard, users, statsAt(t0), oneAttempt)

	assertErrContains(t, err, `upsert user "mallory"`)
	assertPgError(t, err, checkViolation)

	// the scrape row and alice were written inside the tx and must be rolled back
	if c := countRows(t, st); c != (rowCounts{}) {
		t.Errorf("rows after failure = %+v, want none", c)
	}
}

func TestPersistScrape_InsertEntriesFails(t *testing.T) {
	t.Parallel()
	st := newTestStore(t)

	// rank 0 passes upsertUsers (users has no rank) but violates scrape_entries CHECK (rank > 0)
	users := []*models.User{fullUser(1, "alice", 1), fullUser(2, "bob", 0)}
	err := st.PersistScrape(context.Background(), models.MonthlyLeaderboard, users, statsAt(t0), oneAttempt)

	assertErrContains(t, err, "copy entries")
	assertPgError(t, err, checkViolation)

	// users were upserted successfully before the copy failed; all of it must roll back
	if c := countRows(t, st); c != (rowCounts{}) {
		t.Errorf("rows after failure = %+v, want none", c)
	}
}

func TestPersistScrapeFailure(t *testing.T) {
	t.Parallel()
	st := newTestStore(t)
	ctx := context.Background()

	expStage := "scrape"
	expScrapeAttempts, expPersistAttempts := 4, 0
	attempts := Attempts{Scrape: expScrapeAttempts, Persist: expPersistAttempts}
	const errMessage = "site down"

	for _, lb := range []models.Leaderboard{
		models.MonthlyLeaderboard,
		models.GlobalLeaderboard,
	} {
		t.Run(lb.String(), func(t *testing.T) {
			if err := st.PersistScrapeFailure(ctx, lb, expStage, attempts, fmt.Errorf(errMessage)); err != nil {
				t.Fatal(err)
			}

			var kind, stage, message string
			var scrapeAttempts, persistAttempts int

			err := st.pool.QueryRow(ctx,
				`SELECT kind::text, stage::text, scrape_attempts, persist_attempts, error FROM scrape_failures`,
			).Scan(&kind, &stage, &scrapeAttempts, &persistAttempts, &message)
			if err != nil {
				t.Fatal(err)
			}

			if kind != models.MonthlyLeaderboard.DBKind() || stage != expStage ||
				scrapeAttempts != expScrapeAttempts || persistAttempts != expPersistAttempts ||
				message != errMessage {
				t.Errorf(
					"row = {%s %s %d %d %q}, want {%s %s %d %d %q}",
					kind, stage, scrapeAttempts, persistAttempts, message,
					lb.DBKind(), expStage, expScrapeAttempts, expPersistAttempts, errMessage,
				)
			}
		})
	}
}

func TestPersistScrape_UnknownConnectIsNull(t *testing.T) {
	t.Parallel()
	st := newTestStore(t)
	ctx := context.Background()

	stats := statsAt(t0)
	stats.WarmErr = errors.New("warm-up failed")
	if err := st.PersistScrape(
		ctx, models.MonthlyLeaderboard,
		nil, stats, oneAttempt,
	); err != nil {
		t.Fatal(err)
	}

	var connectMs *int
	if err := st.pool.QueryRow(ctx, `SELECT connect_ms FROM scrapes`).Scan(&connectMs); err != nil {
		t.Fatal(err)
	}

	if connectMs != nil {
		t.Errorf("connect_ms = %d, want nil on warm-up failures", *connectMs)
	}
}
