package store

import (
	"context"
	"errors"
	"math"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"

	"watari/internal/models"
	"watari/internal/scraper"
	"watari/internal/testdb"
)

func TestMain(m *testing.M) { os.Exit(testdb.Run(m)) }

func newTestStore(t *testing.T) *Store {
	t.Helper()
	return New(testdb.Pool(t))
}

var (
	t0         = time.Date(2026, time.April, 19, 12, 0, 0, 0, time.UTC)
	oneAttempt = Attempts{Scrape: 1, Persist: 1}
)

// SQLSTATE codes (https://www.postgresql.org/docs/current/errcodes-appendix.html)
const (
	foreignKeyViolation = "23503"
	checkViolation      = "23514"
)

func testUser(uid int, username string, rank int) *models.User {
	return &models.User{
		UID:        uid,
		Rank:       rank,
		Username:   username,
		LastActive: t0,
	}
}

// fullUser returns a user with every persisted field set, for round-trip checks
func fullUser(uid int, username string, rank int) *models.User {
	return &models.User{
		UID:            uid,
		Rank:           rank,
		Username:       username,
		LastActive:     t0.Add(-time.Duration(uid) * time.Hour),
		Solved:         10 * uid,
		Attempted:      12 * uid,
		AcceptanceRate: 0.83,
		AverageTime:    41.5,
		AveragePoints:  7.25,
		TotalPoints:    100 * uid,
		MemberSince:    time.Date(2022, time.April, 3, 18, 30, 0, 0, models.SiteLocation),
	}
}

func statsAt(at time.Time) *scraper.Stats {
	return &scraper.Stats{
		At:       at,
		Duration: 800 * time.Millisecond,
		Connect:  150 * time.Millisecond,
		WarmErr:  nil,
	}
}

// seedUsers inserts users directly, bypassing upsertUsers
func seedUsers(t *testing.T, st *Store, users ...*models.User) {
	t.Helper()
	for _, u := range users {
		if _, err := st.pool.Exec(context.Background(),
			`INSERT INTO users (uid, username, member_since) VALUES ($1, $2, $3)`,
			u.UID, u.Username, memberSince(u.MemberSince),
		); err != nil {
			t.Fatalf("seed user %d: %v", u.UID, err)
		}
	}
}

// insertScrapeRow inserts a bare scrape and returns its id
func insertScrapeRow(t *testing.T, st *Store) int64 {
	t.Helper()
	var id int64
	err := st.pool.QueryRow(context.Background(),
		`INSERT INTO scrapes (kind, scraped_at, duration_ms) VALUES ('global', $1, 0) RETURNING scrape_id`,
		t0,
	).Scan(&id)
	if err != nil {
		t.Fatalf("insert scrape row: %v", err)
	}
	return id
}

// rejectUsername makes the users table refuse rows with the given username, so
// write failures come from real Postgres rather than a mock
func rejectUsername(t *testing.T, st *Store, username string) {
	t.Helper()
	sql := "ALTER TABLE users ADD CONSTRAINT reject_username CHECK (username <> " + quoteLiteral(username) + ")"
	if _, err := st.pool.Exec(context.Background(), sql); err != nil {
		t.Fatalf("add reject_username constraint: %v", err)
	}
}

func quoteLiteral(s string) string {
	return "'" + strings.ReplaceAll(s, "'", "''") + "'"
}

func persist(t *testing.T, st *Store, lb models.Leaderboard, at time.Time, users ...*models.User) {
	t.Helper()
	if err := st.PersistScrape(context.Background(), lb, users, statsAt(at), oneAttempt); err != nil {
		t.Fatalf("PersistScrape: %v", err)
	}
}

type userRow struct {
	username    string
	memberSince *time.Time
}

func loadUsers(t *testing.T, st *Store) map[int]userRow {
	t.Helper()
	rows, err := st.pool.Query(context.Background(), `SELECT uid, username, member_since FROM users`)
	if err != nil {
		t.Fatalf("query users: %v", err)
	}
	defer rows.Close()

	got := map[int]userRow{}
	for rows.Next() {
		var uid int
		var r userRow
		if err := rows.Scan(&uid, &r.username, &r.memberSince); err != nil {
			t.Fatalf("scan user: %v", err)
		}
		got[uid] = r
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("iterate users: %v", err)
	}
	return got
}

// loadEntries reads a scrape's entries back as users, keyed by uid
func loadEntries(t *testing.T, st *Store, scrapeID int64) map[int]*models.User {
	t.Helper()
	rows, err := st.q.GetScrapeEntries(context.Background(), scrapeID)
	if err != nil {
		t.Fatalf("GetScrapeEntries: %v", err)
	}

	users := make([]*models.User, len(rows))
	for i, r := range rows {
		users[i] = &models.User{
			UID:            int(r.Uid),
			Rank:           int(r.Rank),
			Username:       r.Username,
			LastActive:     r.LastActive.Time,
			Solved:         int(r.Solved),
			Attempted:      int(r.Attempted),
			AcceptanceRate: r.AcceptanceRate,
			AverageTime:    r.AvgTimeS,
			AveragePoints:  r.AvgPoints,
			TotalPoints:    int(r.TotalPoints),
		}
	}
	return byUID(users)
}

func byUID(users []*models.User) map[int]*models.User {
	m := make(map[int]*models.User, len(users))
	for _, u := range users {
		m[u.UID] = u
	}
	return m
}

type rowCounts struct{ scrapes, users, entries int }

func countRows(t *testing.T, st *Store) rowCounts {
	t.Helper()
	var c rowCounts
	if err := st.pool.QueryRow(context.Background(), `SELECT
		(SELECT COUNT(*) FROM scrapes),
		(SELECT COUNT(*) FROM users),
		(SELECT COUNT(*) FROM scrape_entries)`,
	).Scan(&c.scrapes, &c.users, &c.entries); err != nil {
		t.Fatalf("count rows: %v", err)
	}
	return c
}

func onlyScrapeID(t *testing.T, st *Store) int64 {
	t.Helper()
	var id int64
	if err := st.pool.QueryRow(context.Background(), `SELECT scrape_id FROM scrapes`).Scan(&id); err != nil {
		t.Fatalf("select scrape_id: %v", err)
	}
	return id
}

func assertSameUser(t *testing.T, got, want *models.User) {
	t.Helper()
	if got == nil {
		t.Fatalf("user %d (@%s) missing", want.UID, want.Username)
	}

	near := func(a, b float64) bool { return math.Abs(b-a) < 1e-9 }

	if got.UID != want.UID || got.Rank != want.Rank || got.Username != want.Username ||
		got.Solved != want.Solved || got.Attempted != want.Attempted || got.TotalPoints != want.TotalPoints ||
		!near(got.AcceptanceRate, want.AcceptanceRate) || !near(got.AverageTime, want.AverageTime) ||
		!near(got.AveragePoints, want.AveragePoints) || !got.LastActive.Equal(want.LastActive) {
		t.Errorf("user round-trip mismatch:\n got  %+v\n want %+v", got, want)
	}
}

// assertPgError checks that err wraps a Postgres error with the given SQLSTATE
func assertPgError(t *testing.T, err error, code string) {
	t.Helper()
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) {
		t.Fatalf("err = %v, want a *pgconn.PgError", err)
	}
	if pgErr.Code != code {
		t.Errorf("SQLSTATE = %s (%s), want %s", pgErr.Code, pgErr.Message, code)
	}
}

func assertErrContains(t *testing.T, err error, substr string) {
	t.Helper()
	if err == nil {
		t.Fatalf("err = nil, want error containing %q", substr)
	}
	if !strings.Contains(err.Error(), substr) {
		t.Errorf("err = %q, want it to contain %q", err, substr)
	}
}

func dateOnly(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}
