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

	"watari/internal/daemon"
	"watari/internal/scraper"
	"watari/internal/store"
)

const pingTimeout = 6 * time.Second

func main() {
	log := slog.New(slog.NewTextHandler(os.Stderr, nil))
	if err := run(log); err != nil && !errors.Is(err, context.Canceled) {
		log.Error("fatal", "err", err)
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

	cfg, report, err := daemon.ConfigFromEnv(daemon.DefaultConfig(), os.Environ())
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

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		return errors.New("DATABASE_URL not set")
	}

	pool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		return fmt.Errorf("connect db: %w", err)
	}
	defer pool.Close()

	pingCtx, cancel := context.WithTimeout(ctx, pingTimeout)
	defer cancel()

	if err := pool.Ping(pingCtx); err != nil {
		return fmt.Errorf("ping db: %v", err)
	}
	log.Info("connected to db")

	d := daemon.New(
		scraper.NewClient(),
		store.New(pool),
		cfg,
		log,
	)

	return d.Run(ctx)
}
