// Command pipeline run per configured leaderboard once, then exists.
//
// Designed to be interfaced with through a scheduler. Examples:
//   - Google Cloud Scheduler → Cloud Run Job
//   - Amazon EventBridge → ECS
//   - Kubernetes (k8s)
//   - CronJob
//   - cron
//   - etc.
//
// Contract with the platform:
//   - config: env vars only (DATABASE_URL, WATARI_*); .env is loaded if present
//   - logs: JSON lines on stderr, with Cloud Logging's severity/message keys
//   - shutdown: SIGTERM/SIGINT cancel the run; failures are still recorded
//   - result: exit 0 if every run succeeded, 1 otherwise
package main

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"

	"watari/internal/pipeline"
	"watari/internal/scraper"
	"watari/internal/store"
)

const pingTimeout = 6 * time.Second

func main() {
	log := newLogger()
	if err := run(log); err != nil {
		log.Error("pipeline failed", "err", err)
		os.Exit(1)
	}
}

func run(log *slog.Logger) error {
	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	if err := godotenv.Load(); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("load .env: %w", err)
	}

	cfg, report, err := pipeline.ConfigFromEnv(pipeline.DefaultConfig(), os.Environ())
	if err != nil {
		for issue := range strings.SplitSeq(err.Error(), "\n") {
			log.Error("invalid config", "issue", issue)
		}
		return errors.New("invalid config")
	}
	for _, key := range report.Unknown {
		log.Warn("ignoring unknown env variable", "key", key)
	}
	log.Info("config loaded", "config", cfg, "env_overrides", report.Overrides)

	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		return errors.New("DATABASE_URL not set")
	}

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return fmt.Errorf("connect db: %w", err)
	}
	defer pool.Close()

	pingCtx, cancel := context.WithTimeout(ctx, pingTimeout)
	defer cancel()
	if err := pool.Ping(pingCtx); err != nil {
		return fmt.Errorf("ping db: %w", err)
	}
	log.Info("connected to db")

	start := time.Now()
	err = pipeline.New(
		scraper.NewClient(),
		store.New(pool),
		cfg,
		log,
	).Run(ctx)
	if err != nil {
		return err
	}

	log.Info("pipeline complete", "runs", len(cfg.Runs), "elapsed", time.Since(start))
	return nil
}

// JSON logs on stderr
func newLogger() *slog.Logger {
	return slog.New(slog.NewJSONHandler(os.Stderr, &slog.HandlerOptions{
		ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
			// Override JSON nanosecond parsing of durations
			if a.Value.Kind() == slog.KindDuration {
				a.Value = slog.StringValue(a.Value.Duration().String())
			}
			if len(groups) > 0 {
				return a
			}
			switch a.Key {
			case slog.LevelKey:
				a.Key = "severity"
				if lvl, ok := a.Value.Any().(slog.Level); ok && lvl == slog.LevelWarn {
					a.Value = slog.StringValue("WARNING")
				}
			case slog.MessageKey:
				a.Key = "message"
			}
			return a
		},
	}))
}
