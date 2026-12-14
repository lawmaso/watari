package pipeline

import (
	"errors"
	"fmt"
	"log/slog"
	"time"

	"watari/internal/backoff"
	"watari/internal/models"
)

// A leaderboard run (scrape + persist) with timeout.
// Scheduling is decided by whoever runs the process, not the pipeline.
type Run struct {
	Leaderboard models.Leaderboard
	Timeout     time.Duration // time per scrape attempt
}

type Config struct {
	Runs    []Run
	Backoff backoff.Policy
}

func DefaultConfig() Config {
	return Config{
		Runs: []Run{
			{Leaderboard: models.MonthlyLeaderboard, Timeout: 30 * time.Second},
			{Leaderboard: models.GlobalLeaderboard, Timeout: 1 * time.Minute},
		},
		Backoff: backoff.Policy{
			Initial:     1 * time.Second,
			Max:         1 * time.Minute,
			Factor:      2,
			MaxAttempts: 4,
		},
	}
}

// Reports every semantic problem with [Config] c, joined into one error.
func (c Config) Validate() error {
	var errs []error

	if len(c.Runs) == 0 {
		errs = append(errs, errors.New("no runs configured"))
	}

	seen := make(map[models.Leaderboard]bool, len(c.Runs))
	for _, run := range c.Runs {
		kind := run.Leaderboard.DBKind()
		if _, err := models.ParseLeaderboard(kind); err != nil {
			errs = append(errs, fmt.Errorf("run: %w", err))
			continue
		}
		if seen[run.Leaderboard] {
			errs = append(errs, fmt.Errorf("%s run: configured more than once", kind))
		}
		seen[run.Leaderboard] = true

		if run.Timeout <= 0 {
			errs = append(errs, fmt.Errorf("%s run: timeout must be a positive real, got %v", kind, run.Timeout))
		}
	}

	if err := c.Backoff.Validate(); err != nil {
		errs = append(errs, err)
	}

	return errors.Join(errs...)
}

// Renders the effective config as a single structured log attribute
func (c Config) LogValue() slog.Value {
	attrs := make([]slog.Attr, 0, len(c.Runs)+1)
	for _, run := range c.Runs {
		attrs = append(attrs, slog.Group(run.Leaderboard.DBKind(),
			"timeout", run.Timeout,
		))
	}
	attrs = append(attrs, slog.Group("backoff",
		"initial", c.Backoff.Initial,
		"max", c.Backoff.Max,
		"factor", c.Backoff.Factor,
		"max_attempts", c.Backoff.MaxAttempts,
		"jitter", c.Backoff.Jitter.String(),
	))
	return slog.GroupValue(attrs...)
}
