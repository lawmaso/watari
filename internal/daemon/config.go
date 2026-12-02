package daemon

import (
	"errors"
	"fmt"
	"log/slog"
	"time"

	"watari/internal/models"
)

// The shortest allowed time between scrape attempts
const MinInterval = 10 * time.Minute

// Upper bounds for retry backoffs
const (
	MaxBackoff       = 1 * time.Hour
	MaxBackoffFactor = 10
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

// Reports every semantic problem with [Config] c, joined into one error.
func (c Config) Validate() error {
	var errs []error

	if len(c.Jobs) == 0 {
		errs = append(errs, errors.New("no jobs configured"))
	}

	seen := make(map[models.Leaderboard]bool, len(c.Jobs))
	for _, j := range c.Jobs {
		kind := j.Leaderboard.DBKind()
		if _, err := models.ParseLeaderboard(kind); err != nil {
			errs = append(errs, fmt.Errorf("job: %w", err))
			continue
		}
		if seen[j.Leaderboard] {
			errs = append(errs, fmt.Errorf("%s job: configured more than once", kind))
		}
		seen[j.Leaderboard] = true

		if j.Interval < MinInterval {
			errs = append(errs, fmt.Errorf(
				"%s job: interval %v is below min %v", kind, j.Interval, MinInterval,
			))
		}
		if j.Timeout <= 0 {
			errs = append(errs, fmt.Errorf("%s job: timeout must be a positive real, got %v", kind, j.Timeout))
		} else if j.Timeout >= j.Interval {
			errs = append(errs, fmt.Errorf(
				"%s job: timeout %v must be less than interval %v", kind, j.Timeout, j.Interval,
			))
		}
	}

	if err := c.Backoff.validate(); err != nil {
		errs = append(errs, err)
	}

	return errors.Join(errs...)
}

func (b Backoff) validate() error {
	var errs []error

	// retry() only ever multiplies delay, so 0 would retry with no wait at all
	if b.Initial <= 0 {
		errs = append(errs, fmt.Errorf("backoff: initial must be positive, got %v", b.Initial))
	}
	if b.Max < b.Initial {
		errs = append(errs, fmt.Errorf(
			"backoff: max %v must be >= initial %v", b.Max, b.Initial,
		))
	}
	// Bounding max and factor keeps retry()'s float->Duration conversion from
	// overflowing into a negative delay (which would panic in rand.N)
	if b.Max > MaxBackoff {
		errs = append(errs, fmt.Errorf("backoff: max %v exceeds limit %v", b.Max, MaxBackoff))
	}
	// Negated form also rejects NaN
	if !(b.Factor >= 1 && b.Factor <= MaxBackoffFactor) {
		errs = append(errs, fmt.Errorf(
			"backoff: factor must be between 1 and %v, got %v", MaxBackoffFactor, b.Factor,
		))
	}
	if b.MaxAttempts < 1 {
		errs = append(errs, fmt.Errorf("backoff: max attempts must be >= 1, got %d", b.MaxAttempts))
	}

	return errors.Join(errs...)
}

// Renders the effective config as a single structured log attribute
func (c Config) LogValue() slog.Value {
	attrs := make([]slog.Attr, 0, len(c.Jobs)+1)
	for _, j := range c.Jobs {
		attrs = append(attrs, slog.Group(j.Leaderboard.DBKind(),
			"interval", j.Interval,
			"timeout", j.Timeout,
		))
	}
	attrs = append(attrs, slog.Group("backoff",
		"initial", c.Backoff.Initial,
		"max", c.Backoff.Max,
		"factor", c.Backoff.Factor,
		"max_attempts", c.Backoff.MaxAttempts,
	))
	return slog.GroupValue(attrs...)
}
