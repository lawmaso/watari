package store

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"watari/internal/models"
)

const invalidParameter = "22023"

// et returns a wall-clock time in the site's timezone
func et(year int, month time.Month, day, hour int) time.Time {
	return time.Date(year, month, day, hour, 0, 0, 0, models.SiteLocation)
}

func player(uid int, name string, rank, points, solved int) *models.User {
	return &models.User{
		UID:            uid,
		Username:       name,
		Rank:           rank,
		TotalPoints:    points,
		Solved:         solved,
		Attempted:      solved + 1,
		AcceptanceRate: 90,
		AverageTime:    60,
		AveragePoints:  float64(points) / float64(max(solved, 1)),
		LastActive:     et(2026, time.April, 1, 0),
	}
}

// queryRows scans each row into a T, matching columns to `db` tags. Columns
// without a matching field are discarded, so tests can SELECT * and declare
// only the fields they check
func queryRows[T any](t *testing.T, st *Store, sql string, args ...any) []T {
	t.Helper()
	rows, err := st.pool.Query(context.Background(), sql, args...)
	if err != nil {
		t.Fatalf("query %q: %v", sql, err)
	}

	got, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (T, error) {
		var out T
		v := reflect.ValueOf(&out).Elem()
		fields := map[string]int{}
		for i := range v.NumField() {
			if tag := v.Type().Field(i).Tag.Get("db"); tag != "" {
				fields[tag] = i
			}
		}

		dest := make([]any, len(row.FieldDescriptions()))
		for i, fd := range row.FieldDescriptions() {
			if idx, ok := fields[fd.Name]; ok {
				dest[i] = v.Field(idx).Addr().Interface()
			} else {
				dest[i] = new(any)
			}
		}
		return out, row.Scan(dest...)
	})
	if err != nil {
		t.Fatalf("collect %q: %v", sql, err)
	}
	return got
}

func wantSQLState(t *testing.T, err error, code string) {
	t.Helper()
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != code {
		t.Fatalf("err = %v, want SQLSTATE %s", err, code)
	}
}

func scrapeIDs(t *testing.T, st *Store) []int64 {
	t.Helper()
	type row struct {
		ScrapeID int64 `db:"scrape_id"`
	}
	var ids []int64
	for _, r := range queryRows[row](t, st, `SELECT scrape_id FROM scrapes ORDER BY scraped_at`) {
		ids = append(ids, r.ScrapeID)
	}
	return ids
}

func TestScrapeHash_SetOnInsertAndMatchesContent(t *testing.T) {
	t.Parallel()
	st := newTestStore(t)

	persist(t, st, models.GlobalLeaderboard, t0, player(1, "alice", 1, 100, 10))
	persist(t, st, models.GlobalLeaderboard, t0.Add(time.Hour), player(1, "alice", 1, 100, 10))
	persist(t, st, models.GlobalLeaderboard, t0.Add(2*time.Hour), player(1, "alice", 1, 110, 11))

	type row struct {
		Hash     []byte `db:"scrape_hash"`
		Computed []byte `db:"computed"`
	}
	rows := queryRows[row](t, st,
		`SELECT scrape_hash, compute_scrape_hash(scrape_id) AS computed FROM scrapes ORDER BY scraped_at`)

	for i, r := range rows {
		if len(r.Hash) == 0 {
			t.Fatalf("scrape %d: scrape_hash not set", i)
		}
		if string(r.Hash) != string(r.Computed) {
			t.Errorf("scrape %d: stored hash differs from compute_scrape_hash", i)
		}
	}
	if string(rows[0].Hash) != string(rows[1].Hash) {
		t.Error("identical scrapes have different hashes")
	}
	if string(rows[1].Hash) == string(rows[2].Hash) {
		t.Error("changed scrape kept the same hash")
	}
}

type pairRow struct {
	CurrentID  int64      `db:"curr_id"`
	BaselineID *int64     `db:"prev_id"`
	Period     *time.Time `db:"period"`
	Fallback   bool       `db:"fallback"`
}

// month returns the period date of a monthly leaderboard
func month(year int, m time.Month) *time.Time {
	d := time.Date(year, m, 1, 0, 0, 0, 0, time.UTC)
	return &d
}

func scrapePair(t *testing.T, st *Store, kind string, period *time.Time, vs string, vsAt ...time.Time) pairRow {
	t.Helper()
	var at *time.Time
	if len(vsAt) > 0 {
		at = &vsAt[0]
	}
	rows := queryRows[pairRow](t, st,
		`SELECT * FROM resolve_scrape_pair($1, $2, $3, NULL, $4)`, kind, period, vs, at)
	if len(rows) != 1 {
		t.Fatalf("resolve_scrape_pair(%s, %v, %s) returned %d rows, want 1", kind, period, vs, len(rows))
	}
	return rows[0]
}

func TestScrapePair_Baselines(t *testing.T) {
	t.Parallel()
	st := newTestStore(t)

	// a, b changed, c repeats b
	persist(t, st, models.GlobalLeaderboard, t0, player(1, "alice", 1, 100, 10))
	persist(t, st, models.GlobalLeaderboard, t0.Add(25*time.Hour), player(1, "alice", 1, 120, 12))
	persist(t, st, models.GlobalLeaderboard, t0.Add(26*time.Hour), player(1, "alice", 1, 120, 12))
	ids := scrapeIDs(t, st)
	a, b, c := ids[0], ids[1], ids[2]

	tests := []struct {
		vs   string
		want int64
	}{
		{"last_change", a},
		{"previous", b},
		{"24h", a},
		{"1d", a},
		{"period_start", a},
	}
	for _, tt := range tests {
		got := scrapePair(t, st, "global", nil, tt.vs)
		if got.CurrentID != c {
			t.Errorf("%s: current = %d, want %d", tt.vs, got.CurrentID, c)
		}
		if got.BaselineID == nil || *got.BaselineID != tt.want {
			t.Errorf("%s: baseline = %v, want %d", tt.vs, got.BaselineID, tt.want)
		}
		if got.Fallback {
			t.Errorf("%s: fallback = true, want false", tt.vs)
		}
	}
}

func TestScrapePair_MonthlyStaysInPeriod(t *testing.T) {
	t.Parallel()
	st := newTestStore(t)

	persist(t, st, models.MonthlyLeaderboard, et(2026, time.April, 30, 22), player(1, "alice", 1, 900, 90))
	persist(t, st, models.MonthlyLeaderboard, et(2026, time.May, 1, 2), player(1, "alice", 1, 10, 1))
	persist(t, st, models.MonthlyLeaderboard, et(2026, time.May, 1, 3), player(1, "alice", 1, 20, 2))
	ids := scrapeIDs(t, st)

	got := scrapePair(t, st, "monthly", month(2026, time.May), "24h")
	if got.BaselineID == nil || *got.BaselineID != ids[1] || !got.Fallback {
		t.Errorf("24h: baseline = %v fallback = %v, want %d (first of May) with fallback",
			got.BaselineID, got.Fallback, ids[1])
	}
	if got.Period == nil || !got.Period.Equal(time.Date(2026, time.May, 1, 0, 0, 0, 0, time.UTC)) {
		t.Errorf("period = %v, want 2026-05-01", got.Period)
	}

	got = scrapePair(t, st, "monthly", month(2026, time.May), "last_change")
	if got.BaselineID == nil || *got.BaselineID != ids[1] {
		t.Errorf("last_change: baseline = %v, want %d", got.BaselineID, ids[1])
	}
}

func TestScrapePair_SingleScrapeHasNoBaseline(t *testing.T) {
	t.Parallel()
	st := newTestStore(t)

	persist(t, st, models.GlobalLeaderboard, t0, player(1, "alice", 1, 100, 10))

	got := scrapePair(t, st, "global", nil, "7d")
	if got.BaselineID != nil || got.Fallback {
		t.Errorf("baseline = %v fallback = %v, want none", got.BaselineID, got.Fallback)
	}

	if rows := queryRows[pairRow](t, st, `SELECT * FROM resolve_scrape_pair('monthly', '2026-04-01')`); len(rows) != 0 {
		t.Errorf("no monthly scrapes: got %d rows, want 0", len(rows))
	}
}

func TestScrapePair_PastMonthAndCustomBaseline(t *testing.T) {
	t.Parallel()
	st := newTestStore(t)

	persist(t, st, models.MonthlyLeaderboard, et(2026, time.April, 2, 9), player(1, "alice", 1, 10, 1))
	persist(t, st, models.MonthlyLeaderboard, et(2026, time.April, 10, 9), player(1, "alice", 1, 50, 5))
	persist(t, st, models.MonthlyLeaderboard, et(2026, time.April, 30, 23), player(1, "alice", 1, 90, 9))
	persist(t, st, models.MonthlyLeaderboard, et(2026, time.May, 1, 1), player(1, "alice", 1, 5, 1))
	ids := scrapeIDs(t, st)

	// April stays reachable after May has started
	got := scrapePair(t, st, "monthly", month(2026, time.April), "previous")
	if got.CurrentID != ids[2] || got.BaselineID == nil || *got.BaselineID != ids[1] {
		t.Errorf("april previous = %+v, want current %d baseline %d", got, ids[2], ids[1])
	}

	// custom baseline inside the month
	got = scrapePair(t, st, "monthly", month(2026, time.April), "at", et(2026, time.April, 5, 0))
	if got.BaselineID == nil || *got.BaselineID != ids[0] || got.Fallback {
		t.Errorf("at april 5 = %+v, want baseline %d without fallback", got, ids[0])
	}

	// custom baseline before the month falls back to its first scrape, never March or May
	got = scrapePair(t, st, "monthly", month(2026, time.April), "at", et(2026, time.March, 1, 0))
	if got.BaselineID == nil || *got.BaselineID != ids[0] || !got.Fallback {
		t.Errorf("at march 1 = %+v, want baseline %d with fallback", got, ids[0])
	}

	// 1d: yesterday's close in ET
	got = scrapePair(t, st, "monthly", month(2026, time.April), "1d")
	if got.BaselineID == nil || *got.BaselineID != ids[1] {
		t.Errorf("1d = %+v, want baseline %d", got, ids[1])
	}

	// as-of cutoff is exclusive
	rows := queryRows[pairRow](t, st,
		`SELECT * FROM resolve_scrape_pair('monthly', '2026-04-01', 'previous', $1)`, et(2026, time.April, 30, 23))
	if len(rows) != 1 || rows[0].CurrentID != ids[1] {
		t.Errorf("as of april 30 23:00 = %+v, want current %d", rows, ids[1])
	}
}

func TestScrapePair_RejectsBadInput(t *testing.T) {
	t.Parallel()
	st := newTestStore(t)
	ctx := context.Background()

	for name, sql := range map[string]string{
		"unknown baseline":   `SELECT * FROM resolve_scrape_pair('global', NULL, 'yesterday')`,
		"monthly no period":  `SELECT * FROM resolve_scrape_pair('monthly', NULL)`,
		"monthly mid-month":  `SELECT * FROM resolve_scrape_pair('monthly', '2026-04-15')`,
		"global with period": `SELECT * FROM resolve_scrape_pair('global', '2026-04-01')`,
		"at without time":    `SELECT * FROM resolve_scrape_pair('global', NULL, 'at')`,
		"time without at":    `SELECT * FROM resolve_scrape_pair('global', NULL, '7d', NULL, now())`,
	} {
		t.Run(name, func(t *testing.T) {
			_, err := st.pool.Exec(ctx, sql)
			wantSQLState(t, err, invalidParameter)
		})
	}
}

func TestLeaderboardPeriods(t *testing.T) {
	t.Parallel()
	st := newTestStore(t)

	persist(t, st, models.MonthlyLeaderboard, et(2026, time.April, 2, 9), player(1, "alice", 1, 10, 1))
	persist(t, st, models.MonthlyLeaderboard, et(2026, time.May, 2, 9), player(1, "alice", 1, 10, 1))
	persist(t, st, models.MonthlyLeaderboard, et(2026, time.May, 3, 9), player(1, "alice", 1, 10, 1))
	persist(t, st, models.GlobalLeaderboard, t0, player(1, "alice", 1, 10, 1))

	type row struct {
		Kind    string     `db:"kind"`
		Period  *time.Time `db:"period"`
		Scrapes int        `db:"scrapes"`
	}
	rows := queryRows[row](t, st, `SELECT kind::text, period, scrapes FROM leaderboard_periods()`)
	if len(rows) != 3 {
		t.Fatalf("got %+v, want 3 scopes", rows)
	}
	if rows[0].Kind != "monthly" || !rows[0].Period.Equal(*month(2026, time.May)) || rows[0].Scrapes != 2 {
		t.Errorf("first = %+v, want monthly May with 2 scrapes", rows[0])
	}
	if rows[2].Kind != "global" || rows[2].Period != nil {
		t.Errorf("last = %+v, want global", rows[2])
	}
}

func TestLeaderboardDiff_Statuses(t *testing.T) {
	t.Parallel()
	st := newTestStore(t)

	persist(t, st, models.GlobalLeaderboard, t0,
		player(1, "alice", 1, 300, 30), player(2, "bob", 2, 200, 20))
	persist(t, st, models.GlobalLeaderboard, t0.Add(time.Hour),
		player(2, "bob", 1, 400, 40), player(3, "carol", 2, 250, 25))
	ids := scrapeIDs(t, st)

	type row struct {
		UID        int    `db:"uid"`
		Status     string `db:"status"`
		Rank       *int   `db:"rank"`
		PrevRank   *int   `db:"prev_rank"`
		Points     *int   `db:"total_points"`
		PrevPoints *int   `db:"prev_total_points"`
	}
	rows := queryRows[row](t, st, `SELECT * FROM leaderboard_diff($1, $2)`, ids[1], ids[0])

	if len(rows) != 3 {
		t.Fatalf("got %d rows, want 3", len(rows))
	}
	want := []struct {
		uid    int
		status string
	}{{2, "same"}, {3, "new"}, {1, "dropped"}}
	for i, w := range want {
		if rows[i].UID != w.uid || rows[i].Status != w.status {
			t.Errorf("row %d = uid %d %s, want uid %d %s", i, rows[i].UID, rows[i].Status, w.uid, w.status)
		}
	}
	if bob := rows[0]; *bob.Rank != 1 || *bob.PrevRank != 2 || *bob.Points != 400 || *bob.PrevPoints != 200 {
		t.Errorf("bob = rank %d<-%d points %d<-%d, want 1<-2 400<-200",
			*bob.Rank, *bob.PrevRank, *bob.Points, *bob.PrevPoints)
	}
	if carol := rows[1]; carol.PrevRank != nil {
		t.Errorf("new player has prev_rank %d", *carol.PrevRank)
	}
	if alice := rows[2]; alice.Rank != nil {
		t.Errorf("dropped player has rank %d", *alice.Rank)
	}
}

type seriesRow struct {
	Bucket   time.Time `db:"bucket"`
	ScrapeID int64     `db:"scrape_id"`
	Players  int       `db:"players"`
	Median   float64   `db:"median"`
	Top1     *int      `db:"top1_points"`
	Top10    *int      `db:"top10_points"`
}

func TestLeaderboardSeries_LastScrapePerBucket(t *testing.T) {
	t.Parallel()
	st := newTestStore(t)

	// two scrapes on April 2, one on April 3 (ET)
	persist(t, st, models.MonthlyLeaderboard, et(2026, time.April, 2, 9),
		player(1, "alice", 1, 100, 10), player(2, "bob", 2, 50, 5))
	persist(t, st, models.MonthlyLeaderboard, et(2026, time.April, 2, 21),
		player(1, "alice", 1, 140, 14), player(2, "bob", 2, 60, 6))
	persist(t, st, models.MonthlyLeaderboard, et(2026, time.April, 3, 9),
		player(1, "alice", 1, 150, 15), player(2, "bob", 2, 90, 9), player(3, "carol", 3, 10, 1))
	ids := scrapeIDs(t, st)

	rows := queryRows[seriesRow](t, st,
		`SELECT * FROM leaderboard_series('monthly', '2026-04-01', 'total_points', $1, $2, 'day')`,
		et(2026, time.April, 1, 0), et(2026, time.May, 1, 0))

	if len(rows) != 2 {
		t.Fatalf("got %d buckets, want 2", len(rows))
	}
	if rows[0].ScrapeID != ids[1] {
		t.Errorf("April 2 bucket uses scrape %d, want the later one %d", rows[0].ScrapeID, ids[1])
	}
	if !rows[0].Bucket.Equal(et(2026, time.April, 2, 0)) {
		t.Errorf("bucket = %v, want ET midnight April 2", rows[0].Bucket)
	}
	if rows[0].Median != 100 {
		t.Errorf("median = %v, want 100", rows[0].Median)
	}
	if rows[1].Players != 3 || *rows[1].Top1 != 150 || rows[1].Top10 != nil {
		t.Errorf("April 3 = %d players top1 %v top10 %v, want 3, 150, nil",
			rows[1].Players, *rows[1].Top1, rows[1].Top10)
	}
}

func TestLeaderboardSeries_StaysInPeriod(t *testing.T) {
	t.Parallel()
	st := newTestStore(t)

	persist(t, st, models.MonthlyLeaderboard, et(2026, time.April, 30, 22), player(1, "alice", 1, 900, 90))
	persist(t, st, models.MonthlyLeaderboard, et(2026, time.May, 1, 2), player(1, "alice", 1, 10, 1))

	// a window spanning both months only sees May's scrapes
	rows := queryRows[seriesRow](t, st,
		`SELECT * FROM leaderboard_series('monthly', '2026-05-01', 'total_points', $1, $2, 'day')`,
		et(2026, time.April, 30, 0), et(2026, time.May, 2, 0))
	if len(rows) != 1 || rows[0].Median != 10 {
		t.Errorf("got %+v, want one May bucket with median 10", rows)
	}

	// the window end is exclusive
	rows = queryRows[seriesRow](t, st,
		`SELECT * FROM leaderboard_series('monthly', '2026-05-01', 'total_points', $1, $2)`,
		et(2026, time.May, 1, 0), et(2026, time.May, 1, 2))
	if len(rows) != 0 {
		t.Errorf("got %+v, want no buckets", rows)
	}
}

func TestLeaderboardSeries_RejectsBadInput(t *testing.T) {
	t.Parallel()
	st := newTestStore(t)
	ctx := context.Background()

	tests := []struct {
		name string
		sql  string
		args []any
	}{
		{"monthly without period", `SELECT * FROM leaderboard_series('monthly', NULL, 'solved', $1, $2)`,
			[]any{et(2026, time.April, 20, 0), et(2026, time.May, 1, 0)}},
		{"unknown metric", `SELECT * FROM leaderboard_series('global', NULL, 'username', $1, $2)`,
			[]any{t0, t0.Add(time.Hour)}},
		{"reversed range", `SELECT * FROM leaderboard_series('global', NULL, 'solved', $1, $2)`,
			[]any{t0, t0.Add(-time.Hour)}},
		{"too many buckets", `SELECT * FROM leaderboard_series('global', NULL, 'solved', $1, $2, 'hour')`,
			[]any{t0, t0.Add(60 * 24 * time.Hour)}},
		{"unknown bucket", `SELECT * FROM leaderboard_series('global', NULL, 'solved', $1, $2, 'minute')`,
			[]any{t0, t0.Add(time.Hour)}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := st.pool.Exec(ctx, tt.sql, tt.args...)
			wantSQLState(t, err, invalidParameter)
		})
	}
}

func TestMetricHistogram(t *testing.T) {
	t.Parallel()
	st := newTestStore(t)

	persist(t, st, models.GlobalLeaderboard, t0,
		player(1, "a", 1, 100, 10), player(2, "b", 2, 50, 5))
	persist(t, st, models.GlobalLeaderboard, t0.Add(time.Hour),
		player(1, "a", 1, 100, 10), player(2, "b", 2, 60, 6), player(3, "c", 3, 0, 0))
	ids := scrapeIDs(t, st)

	type row struct {
		Bin   int     `db:"bin"`
		Lo    float64 `db:"lo"`
		Hi    float64 `db:"hi"`
		Now   int     `db:"n_now"`
		Then_ int     `db:"n_then"`
	}
	rows := queryRows[row](t, st, `SELECT * FROM metric_histogram($1, $2, 'total_points', 4)`, ids[1], ids[0])

	if len(rows) != 4 {
		t.Fatalf("got %d bins, want 4", len(rows))
	}
	if rows[0].Lo != 0 || rows[3].Hi != 100 {
		t.Errorf("edges = [%v, %v], want [0, 100]", rows[0].Lo, rows[3].Hi)
	}
	var now, then int
	for _, r := range rows {
		now += r.Now
		then += r.Then_
	}
	if now != 3 || then != 2 {
		t.Errorf("counts = %d now, %d then, want 3 and 2", now, then)
	}
	// the maximum lands in the last bin, not past it
	if rows[3].Now != 1 || rows[3].Then_ != 1 {
		t.Errorf("last bin = %d now, %d then, want 1 and 1", rows[3].Now, rows[3].Then_)
	}

	// one distinct value still gives a usable range
	rows = queryRows[row](t, st, `SELECT * FROM metric_histogram($1, NULL, 'avg_time_s', 3)`, ids[1])
	if len(rows) != 3 || rows[0].Now != 3 {
		t.Errorf("constant metric: got %+v, want all 3 players in bin 1", rows)
	}

	_, err := st.pool.Exec(context.Background(), `SELECT * FROM metric_histogram($1, NULL, 'rank', 0)`, ids[1])
	wantSQLState(t, err, invalidParameter)
}

func TestMetricSummary(t *testing.T) {
	t.Parallel()
	st := newTestStore(t)

	persist(t, st, models.GlobalLeaderboard, t0,
		player(1, "a", 1, 100, 10), player(2, "b", 2, 50, 5))
	persist(t, st, models.GlobalLeaderboard, t0.Add(time.Hour),
		player(1, "a", 1, 100, 10), player(2, "b", 2, 60, 6), player(3, "c", 3, 20, 2))
	ids := scrapeIDs(t, st)

	type row struct {
		Side   string  `db:"side"`
		N      int     `db:"n"`
		Mean   float64 `db:"mean"`
		Median float64 `db:"median"`
	}
	rows := queryRows[row](t, st, `SELECT * FROM metric_summary($1, $2, 'total_points')`, ids[1], ids[0])

	if len(rows) != 2 || rows[0].Side != "now" || rows[1].Side != "then" {
		t.Fatalf("got %+v, want now then then", rows)
	}
	if rows[0].N != 3 || rows[0].Mean != 60 || rows[0].Median != 60 {
		t.Errorf("now = %+v, want n 3 mean 60 median 60", rows[0])
	}
	if rows[1].N != 2 || rows[1].Mean != 75 {
		t.Errorf("then = %+v, want n 2 mean 75", rows[1])
	}
}

func TestUserHistoryAndProfile(t *testing.T) {
	t.Parallel()
	st := newTestStore(t)

	persist(t, st, models.GlobalLeaderboard, t0,
		player(1, "alice", 2, 100, 10), player(2, "bob", 1, 200, 20))
	persist(t, st, models.GlobalLeaderboard, t0.Add(30*time.Minute),
		player(1, "alice", 1, 300, 30), player(2, "bob", 2, 200, 20))
	persist(t, st, models.GlobalLeaderboard, t0.Add(2*time.Hour), player(2, "bob", 1, 200, 20))

	type row struct {
		UID       int  `db:"uid"`
		Present   bool `db:"present"`
		Rank      *int `db:"rank"`
		Points    *int `db:"total_points"`
		BoardSize int  `db:"leaderboard_size"`
	}
	rows := queryRows[row](t, st,
		`SELECT * FROM users_history('{1,2}', 'global', NULL, $1, $2)`, t0.Add(-time.Hour), t0.Add(3*time.Hour))

	// hourly buckets: both early scrapes share one; alice is absent from the last
	if len(rows) != 4 {
		t.Fatalf("history = %+v, want 2 buckets x 2 users", rows)
	}
	if a := rows[0]; a.UID != 1 || !a.Present || *a.Rank != 1 || *a.Points != 300 || a.BoardSize != 2 {
		t.Errorf("alice first bucket = %+v, want rank 1, 300 points, board of 2", a)
	}
	if a := rows[2]; a.UID != 1 || a.Present || a.Rank != nil || a.BoardSize != 1 {
		t.Errorf("alice last bucket = %+v, want absent with board of 1", a)
	}
	if b := rows[3]; b.UID != 2 || !b.Present || *b.Rank != 1 {
		t.Errorf("bob last bucket = %+v, want rank 1", b)
	}

	for name, sql := range map[string]string{
		"no uids":           `SELECT * FROM users_history('{}', 'global', NULL, $1, $2)`,
		"monthly no period": `SELECT * FROM users_history('{1}', 'monthly', NULL, $1, $2)`,
	} {
		_, err := st.pool.Exec(context.Background(), sql, t0, t0.Add(time.Hour))
		if err == nil {
			t.Errorf("%s: want error", name)
			continue
		}
		wantSQLState(t, err, invalidParameter)
	}

	type profile struct {
		Username string `db:"username"`
		Global   int    `db:"global_scrapes"`
		Monthly  int    `db:"monthly_scrapes"`
	}
	p := queryRows[profile](t, st, `SELECT * FROM user_profile(1)`)
	if len(p) != 1 || p[0].Username != "alice" || p[0].Global != 2 || p[0].Monthly != 0 {
		t.Errorf("profile = %+v, want alice in 2 global scrapes", p)
	}
	if p := queryRows[profile](t, st, `SELECT * FROM user_profile(999)`); len(p) != 0 {
		t.Errorf("unknown uid: got %+v, want no rows", p)
	}
}
