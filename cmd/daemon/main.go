package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/joho/godotenv"

	"watari/internal/daemon"
	"watari/internal/models"
	"watari/internal/pipeline"
	"watari/internal/scraper"
	"watari/internal/store"
)

func main() {
	log := slog.New(slog.NewTextHandler(os.Stderr, nil))
	if err := run(log); err != nil {
		log.Error("daemon failure", "err", err)
		os.Exit(1)
	}
}

func run(log *slog.Logger) error {
	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGINT,
	)
	defer stop()

	if err := godotenv.Load(); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("load .env: %w", err)
	}

	cfg, report, err := pipeline.ConfigFromEnv(
		pipeline.DefaultConfig(),
		os.Environ(),
	)
	if err != nil {
		return fmt.Errorf("invalid config: %w", err)
	}
	for _, key := range report.Unknown {
		log.Warn("ignoring unknown env var", "key", key)
	}
	log.Info("config loaded", "cfg", cfg, "env_overrides", report.Overrides)

	tasks, err := tasks(cfg.Runs)
	if err != nil {
		return err
	}
	log.Info("created daemon tasks", "tasks", tasks)

	pool, err := store.Connect(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		return err
	}
	log.Info("connected + pinged db")

	ex := pipeline.New(scraper.NewClient(), store.New(pool), cfg, log)
	return daemon.Run(ctx, ex, tasks)
}

func tasks(runs []pipeline.Run) ([]daemon.Task, error) {
	mInterval := flag.Duration("monthly-interval", 2*time.Hour, "how often to scrape the monthly leaderboard")
	gInterval := flag.Duration("global-interval", 6*time.Hour, "how often to scrape the global leaderboard")
	flag.Parse()

	tasks, err := daemon.Tasks(runs, map[models.Leaderboard]time.Duration{
		models.MonthlyLeaderboard: *mInterval,
		models.GlobalLeaderboard:  *gInterval,
	})

	return tasks, err
}
