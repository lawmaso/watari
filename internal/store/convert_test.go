package store

import (
	"testing"
	"time"

	"watari/internal/models"
)

func TestScrapePeriod(t *testing.T) {
	tests := []struct {
		name string
		at   time.Time
	}{
		{"first of month", time.Date(2026, time.April, 1, 0, 0, 0, 0, models.SiteLocation)},
		{"middle of month", time.Date(2026, time.April, 15, 4, 44, 0, 0, models.SiteLocation)},
		{"last of month", time.Date(2026, time.April, 30, 0, 0, 0, 0, models.SiteLocation)},
		{"last instant of month", time.Date(2026, time.April, 30, 23, 59, 59, 999_999_999, models.SiteLocation)},
		{"utc rolled over, site has not", time.Date(2026, time.May, 1, 3, 0, 0, 0, time.UTC)},
	}

	want := time.Date(2026, time.April, 1, 0, 0, 0, 0, time.UTC)

	for _, tt := range tests {
		t.Run("monthly/"+tt.name, func(t *testing.T) {
			got := scrapePeriod(models.MonthlyLeaderboard, tt.at)
			if !got.Valid || !got.Time.Equal(want) {
				t.Errorf("period = %+v, want %+v", got, want)
			}
		})

		t.Run("global/"+tt.name, func(t *testing.T) {
			if got := scrapePeriod(models.GlobalLeaderboard, tt.at); got.Valid {
				t.Errorf("period = %+v, want NULL", got)
			}
		})
	}
}

func TestMemberSince(t *testing.T) {
	if got := memberSince(time.Time{}); got.Valid {
		t.Errorf("memberSince(zero) = %+v, want NULL", got)
	}

	joined := time.Date(2026, time.April, 8, 2, 22, 0, 0, models.SiteLocation)
	want := time.Date(2026, time.April, 8, 0, 0, 0, 0, time.UTC)

	if got := memberSince(joined); !got.Valid || !got.Time.Equal(want) {
		t.Errorf("memberSince(%v) = %+v, want %v", joined, got, want)
	}
}
