package daemon

import (
	"time"

	"watari/internal/models"
)

type Job struct {
	Leaderboard models.Leaderboard
	Interval    time.Duration // time between scrapes
	Timeout     time.Duration // time per scrape attempt
}

type Backoff struct {
	Initial     time.Duration
	Max         time.Duration
	Factor      float64
	MaxAttempts int
}

type Config struct {
	Jobs    []Job
	Backoff Backoff
}

func DefaultConfig() Config {
	return Config{
		Jobs: []Job{
			{
				Leaderboard: models.MonthlyLeaderboard,
				Interval:    1 * time.Hour,
				Timeout:     30 * time.Second,
			},
			{
				Leaderboard: models.GlobalLeaderboard,
				Interval:    2 * time.Hour,
				Timeout:     1 * time.Minute,
			},
		},
		Backoff: Backoff{
			Initial:     1 * time.Second,
			Max:         1 * time.Minute,
			Factor:      2,
			MaxAttempts: 4,
		},
	}
}
