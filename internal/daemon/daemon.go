package daemon

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"watari/internal/models"
	"watari/internal/pipeline"
)

const minInterval = 15 * time.Minute

type Executor interface {
	Execute(ctx context.Context, run pipeline.Run) error
}

type Task struct {
	Run      pipeline.Run
	Interval time.Duration
}

// Builds daemon tasks using pipeline runs and intervals map
func Tasks(
	runs []pipeline.Run,
	intervals map[models.Leaderboard]time.Duration,
) ([]Task, error) {
	tasks := make([]Task, len(runs))
	var errs []error

	for _, run := range runs {
		kind := run.Leaderboard.DBKind()
		interval, mapped := intervals[run.Leaderboard]

		switch {
		case !mapped:
			errs = append(errs, fmt.Errorf("%s: no duration mapped", kind))
		case interval < minInterval:
			errs = append(errs, fmt.Errorf("%s: duration %v must be less than min %v", kind, interval, minInterval))
		case run.Timeout >= interval:
			errs = append(errs, fmt.Errorf("%s: timeout %v must be less than interval %v", kind, run.Timeout, interval))
		default:
			tasks = append(tasks, Task{Run: run, Interval: interval})
		}
	}

	return tasks, errors.Join(errs...)
}

// Run the daemon with these tasks, each on their own schedule
func Run(ctx context.Context, ex Executor, tasks []Task) error {
	var wg sync.WaitGroup
	for _, task := range tasks {
		wg.Go(func() { loop(ctx, ex, task) })
	}
	wg.Wait()
	return ctx.Err()
}

// Loops task using its interval and an executor
func loop(ctx context.Context, ex Executor, task Task) {
	t := time.NewTimer(0)
	defer t.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			_ = ex.Execute(ctx, task.Run)
			t.Reset(task.Interval)
		}
	}
}
