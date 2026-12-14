// Pipeline interface to run one scrape + persist pass per configured
// leaderboard with an error return. Scheduling belongs to the client.
package pipeline

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"watari/internal/backoff"
	"watari/internal/models"
	"watari/internal/scraper"
	"watari/internal/store"
)

// How long recording a failure may take once the run's own ctx is done.
// Kept well under Cloud Run's ~10s SIGTERM → SIGKILL grace period
const failureWriteTimeout = 5 * time.Second

type Scraper interface {
	ScrapeUsers(
		ctx context.Context,
		lb models.Leaderboard,
	) ([]*models.User, *scraper.Stats, error)
}

type Store interface {
	PersistScrape(
		ctx context.Context,
		lb models.Leaderboard,
		users []*models.User,
		stats *scraper.Stats,
		attempts store.Attempts,
	) error

	PersistScrapeFailure(
		ctx context.Context,
		lb models.Leaderboard,
		stage string,
		attempts store.Attempts,
		cause error,
	) error
}

type Runner struct {
	scraper Scraper
	store   Store
	cfg     Config
	log     *slog.Logger
}

func New(scraper Scraper, store Store, cfg Config, log *slog.Logger) *Runner {
	return &Runner{
		scraper: scraper,
		store:   store,
		cfg:     cfg,
		log:     log,
	}
}

// Executes every run in the configuration concurrently and
// awaits the return of each. Failures are joined into a single
// error, which is returned (nil if all succeed)
func (r *Runner) Run(ctx context.Context) error {
	errs := make([]error, len(r.cfg.Runs))

	var wg sync.WaitGroup
	for i, run := range r.cfg.Runs {
		wg.Go(func() { errs[i] = r.Execute(ctx, run) })
	}
	wg.Wait()

	return errors.Join(errs...)
}

// Execute scrapes then persists one leaderboard, retrying each stage per the
// backoff policy. On failure the attempt is recorded in the store and the
// cause is returned, prefixed with the leaderboard kind
func (r *Runner) Execute(ctx context.Context, run Run) error {
	kind := run.Leaderboard.DBKind()
	log := r.log.With("leaderboard", kind)

	var (
		users    []*models.User
		stats    *scraper.Stats
		attempts store.Attempts
	)

	ops := []struct {
		op string
		fn func(context.Context) error
	}{
		{"scrape", func(ctx context.Context) error {
			attempts.Scrape++
			ctx, cancel := context.WithTimeout(ctx, run.Timeout)
			defer cancel()

			var err error
			users, stats, err = r.scraper.ScrapeUsers(ctx, run.Leaderboard)
			return err
		}},
		{"persist", func(ctx context.Context) error {
			attempts.Persist++
			return r.store.PersistScrape(ctx, run.Leaderboard, users, stats, attempts)
		}},
	}

	for _, op := range ops {
		if err := backoff.Retry(ctx, r.cfg.Backoff, log, op.op, op.fn); err != nil {
			r.persistFailure(ctx, run, op.op, attempts, err, log)
			return fmt.Errorf("%s: %w", kind, err)
		}
	}

	log.Info(
		"run complete", "users", len(users),
		"scrape_time", stats.Duration,
	)
	return nil
}

func (r *Runner) persistFailure(
	ctx context.Context,
	run Run,
	stage string,
	att store.Attempts,
	cause error,
	log *slog.Logger,
) {
	log.Error("run failed", "stage", stage, "err", cause)

	// NOTE: use a fresh ctx since the original ctx may be the reason for failure
	// (e.g. SIGTERM from the platform on task timeout)
	rctx, cancel := context.WithTimeout(
		context.WithoutCancel(ctx),
		failureWriteTimeout,
	)
	defer cancel()

	if err := r.store.PersistScrapeFailure(
		rctx, run.Leaderboard, stage, att, cause,
	); err != nil {
		log.Error("persist failure", "err", err)
	}
}
