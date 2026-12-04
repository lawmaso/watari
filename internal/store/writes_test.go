package store

import (
	"context"
	"strings"
	"testing"
	"time"

	"watari/internal/models"
)

func TestUpsertUsers_InsertsNewUsers(t *testing.T) {
	t.Parallel()
	st := newTestStore(t)

	withDate := fullUser(1, "alice", 1)
	noDate := testUser(2, "bob", 2) // zero MemberSince -> NULL

	if err := upsertUsers(context.Background(), st.q, []*models.User{withDate, noDate}); err != nil {
		t.Fatal(err)
	}

	got := loadUsers(t, st)
	if len(got) != 2 {
		t.Fatalf("got %d users, want 2", len(got))
	}

	if r := got[1]; r.username != "alice" || r.memberSince == nil ||
		!r.memberSince.Equal(dateOnly(withDate.MemberSince)) {
		t.Errorf("uid 1 = %+v (member_since %v), want alice / %v", r, r.memberSince, dateOnly(withDate.MemberSince))
	}
	if r := got[2]; r.username != "bob" || r.memberSince != nil {
		t.Errorf("uid 2 = %+v (member_since %v), want bob / NULL", r, r.memberSince)
	}
}

func TestUpsertUsers_UpdatesExistingUsers(t *testing.T) {
	t.Parallel()

	oldDate := time.Date(2024, time.January, 10, 0, 0, 0, 0, models.SiteLocation)
	newDate := time.Date(2025, time.June, 20, 0, 0, 0, 0, models.SiteLocation)

	tests := []struct {
		name       string
		seeded     time.Time // zero -> NULL
		upserted   time.Time // zero -> NULL
		wantMember *time.Time
	}{
		{"keeps member_since when new value is NULL", oldDate, time.Time{}, &oldDate},
		{"overwrites member_since when new value is set", oldDate, newDate, &newDate},
		{"fills member_since that was NULL", time.Time{}, newDate, &newDate},
		{"leaves NULL member_since NULL", time.Time{}, time.Time{}, nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			st := newTestStore(t)

			seed := testUser(7, "old_name", 1)
			seed.MemberSince = tt.seeded
			seedUsers(t, st, seed)

			upd := testUser(7, "new_name", 1)
			upd.MemberSince = tt.upserted
			if err := upsertUsers(context.Background(), st.q, []*models.User{upd}); err != nil {
				t.Fatal(err)
			}

			got := loadUsers(t, st)
			if len(got) != 1 {
				t.Fatalf("got %d users, want 1", len(got))
			}

			r := got[7]
			if r.username != "new_name" {
				t.Errorf("username = %q, want new_name", r.username)
			}
			switch {
			case tt.wantMember == nil && r.memberSince != nil:
				t.Errorf("member_since = %v, want NULL", *r.memberSince)
			case tt.wantMember != nil && (r.memberSince == nil || !r.memberSince.Equal(dateOnly(*tt.wantMember))):
				t.Errorf("member_since = %v, want %v", r.memberSince, dateOnly(*tt.wantMember))
			}
		})
	}
}

func TestUpsertUsers_Empty(t *testing.T) {
	t.Parallel()
	st := newTestStore(t)

	if err := upsertUsers(context.Background(), st.q, nil); err != nil {
		t.Fatalf("upsertUsers(nil) = %v, want nil", err)
	}
	if n := len(loadUsers(t, st)); n != 0 {
		t.Errorf("got %d users, want 0", n)
	}
}

func TestUpsertUsers_ReportsFailingUser(t *testing.T) {
	t.Parallel()
	st := newTestStore(t)
	rejectUsername(t, st, "mallory")

	users := []*models.User{testUser(1, "alice", 1), testUser(2, "mallory", 2)}
	err := upsertUsers(context.Background(), st.q, users)

	assertErrContains(t, err, `upsert user "mallory"`)
	assertPgError(t, err, checkViolation)
	if strings.Contains(err.Error(), `"alice"`) {
		t.Errorf("err = %q, should not blame alice", err)
	}
}

func TestInsertEntries_RoundTrip(t *testing.T) {
	t.Parallel()
	st := newTestStore(t)
	ctx := context.Background()

	want := []*models.User{fullUser(1, "alice", 2), fullUser(2, "bob", 1), fullUser(3, "carol", 3)}
	seedUsers(t, st, want...)
	scrapeID := insertScrapeRow(t, st)

	if err := insertEntries(ctx, st.q, scrapeID, want); err != nil {
		t.Fatal(err)
	}

	got := loadEntries(t, st, scrapeID)
	if len(got) != len(want) {
		t.Fatalf("got %d entries, want %d", len(got), len(want))
	}
	for _, u := range want {
		assertSameUser(t, got[u.UID], u)
	}
}

func TestInsertEntries_Empty(t *testing.T) {
	t.Parallel()
	st := newTestStore(t)

	if err := insertEntries(context.Background(), st.q, insertScrapeRow(t, st), nil); err != nil {
		t.Fatalf("insertEntries(nil) = %v, want nil", err)
	}
	if c := countRows(t, st); c.entries != 0 {
		t.Errorf("got %d entries, want 0", c.entries)
	}
}

func TestInsertEntries_Failures(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		seedUser  bool
		badScrape bool
		rank      int
		wantCode  string
	}{
		{"unknown scrape_id", true, true, 1, foreignKeyViolation},
		{"unknown uid", false, false, 1, foreignKeyViolation},
		{"rank violates CHECK", true, false, 0, checkViolation},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			st := newTestStore(t)

			u := fullUser(1, "alice", tt.rank)
			if tt.seedUser {
				seedUsers(t, st, u)
			}
			scrapeID := insertScrapeRow(t, st)
			if tt.badScrape {
				scrapeID += 1000
			}

			err := insertEntries(context.Background(), st.q, scrapeID, []*models.User{u})
			assertErrContains(t, err, "copy entries")
			assertPgError(t, err, tt.wantCode)

			if c := countRows(t, st); c.entries != 0 {
				t.Errorf("got %d entries after failed copy, want 0", c.entries)
			}
		})
	}
}
