package daemon

import (
	"context"
	"errors"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"watari/internal/models"
	"watari/internal/pipeline"
)

// Records each execution as an offset from start, per leaderboard
type fakeExecutor struct {
	mu         sync.Mutex
	start      time.Time
	executions map[models.Leaderboard][]time.Duration
	ctxErrs    []error

	delay time.Duration // simulated work per execution
	err   error         // returned from every execution
	block bool          // block until ctx is done
}

func newFake() *fakeExecutor {
	return &fakeExecutor{
		start:      time.Now(),
		executions: make(map[models.Leaderboard][]time.Duration),
	}
}

func (f *fakeExecutor) Execute(ctx context.Context, run pipeline.Run) error {
	f.mu.Lock()
	f.executions[run.Leaderboard] = append(f.executions[run.Leaderboard], time.Since(f.start))
	f.mu.Unlock()

	if f.block {
		<-ctx.Done()
		f.mu.Lock()
		f.ctxErrs = append(f.ctxErrs, ctx.Err())
		f.mu.Unlock()
		return ctx.Err()
	}
	if f.delay > 0 {
		time.Sleep(f.delay)
	}
	return f.err
}

func (f *fakeExecutor) times(lb models.Leaderboard) []time.Duration {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Clone(f.executions[lb])
}

// Starts Run in the background and returns a channel with its result
func startDaemon(ctx context.Context, ex Executor, tasks []Task) <-chan error {
	done := make(chan error, 1)
	go func() { done <- Run(ctx, ex, tasks) }()
	return done
}

func task(lb models.Leaderboard, interval time.Duration) Task {
	return Task{
		Run:      pipeline.Run{Leaderboard: lb, Timeout: time.Minute},
		Interval: interval,
	}
}

func mins(ms ...int) []time.Duration {
	out := make([]time.Duration, len(ms))
	for i, m := range ms {
		out[i] = time.Duration(m) * time.Minute
	}
	return out
}

func TestTasks_ValidInput(t *testing.T) {
	monthly := pipeline.Run{Leaderboard: models.MonthlyLeaderboard, Timeout: 8 * time.Second}
	global := pipeline.Run{Leaderboard: models.GlobalLeaderboard, Timeout: 30 * time.Second}

	tests := []struct {
		name      string
		runs      []pipeline.Run
		intervals map[models.Leaderboard]time.Duration
		wantTasks []Task
	}{
		{"empty input", []pipeline.Run{}, map[models.Leaderboard]time.Duration{}, []Task{}},
		{"nil input", nil, nil, []Task{}},
		{
			"valid singleton at min interval",
			[]pipeline.Run{monthly},
			map[models.Leaderboard]time.Duration{models.MonthlyLeaderboard: minInterval},
			[]Task{{Run: monthly, Interval: minInterval}},
		},
		{
			"multiple runs keep input order",
			[]pipeline.Run{global, monthly},
			map[models.Leaderboard]time.Duration{
				models.MonthlyLeaderboard: 15 * time.Minute,
				models.GlobalLeaderboard:  time.Hour,
			},
			[]Task{
				{Run: global, Interval: time.Hour},
				{Run: monthly, Interval: 15 * time.Minute},
			},
		},
		{
			"unused intervals are ignored",
			[]pipeline.Run{monthly},
			map[models.Leaderboard]time.Duration{
				models.MonthlyLeaderboard: 20 * time.Minute,
				models.GlobalLeaderboard:  time.Second,
			},
			[]Task{{Run: monthly, Interval: 20 * time.Minute}},
		},
		{
			"timeout just under interval",
			[]pipeline.Run{{Leaderboard: models.MonthlyLeaderboard, Timeout: minInterval - time.Nanosecond}},
			map[models.Leaderboard]time.Duration{models.MonthlyLeaderboard: minInterval},
			[]Task{{
				Run:      pipeline.Run{Leaderboard: models.MonthlyLeaderboard, Timeout: minInterval - time.Nanosecond},
				Interval: minInterval,
			}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tasks, err := Tasks(tt.runs, tt.intervals)
			if err != nil {
				t.Fatalf("err = %v, want nil", err)
			}
			if tasks == nil {
				t.Fatal("tasks = nil, want non-nil slice")
			}
			if !slices.Equal(tasks, tt.wantTasks) {
				t.Errorf("tasks = %+v, want %+v", tasks, tt.wantTasks)
			}
		})
	}
}

func TestTasks_InvalidInput(t *testing.T) {
	monthly := pipeline.Run{Leaderboard: models.MonthlyLeaderboard, Timeout: 8 * time.Second}
	global := pipeline.Run{Leaderboard: models.GlobalLeaderboard, Timeout: 8 * time.Second}

	tests := []struct {
		name      string
		runs      []pipeline.Run
		intervals map[models.Leaderboard]time.Duration
		wantTasks []Task
		wantErrs  []string // substrings expected in the joined error
	}{
		{
			"no interval mapped",
			[]pipeline.Run{monthly},
			map[models.Leaderboard]time.Duration{},
			[]Task{},
			[]string{"monthly: no duration mapped"},
		},
		{
			"nil interval map",
			[]pipeline.Run{monthly},
			nil,
			[]Task{},
			[]string{"monthly: no duration mapped"},
		},
		{
			"interval below min",
			[]pipeline.Run{monthly},
			map[models.Leaderboard]time.Duration{models.MonthlyLeaderboard: minInterval - time.Nanosecond},
			[]Task{},
			[]string{"monthly: duration"},
		},
		{
			"zero interval",
			[]pipeline.Run{monthly},
			map[models.Leaderboard]time.Duration{models.MonthlyLeaderboard: 0},
			[]Task{},
			[]string{"monthly: duration 0s"},
		},
		{
			"negative interval",
			[]pipeline.Run{monthly},
			map[models.Leaderboard]time.Duration{models.MonthlyLeaderboard: -time.Hour},
			[]Task{},
			[]string{"monthly: duration -1h0m0s"},
		},
		{
			"timeout equals interval",
			[]pipeline.Run{{Leaderboard: models.GlobalLeaderboard, Timeout: time.Hour}},
			map[models.Leaderboard]time.Duration{models.GlobalLeaderboard: time.Hour},
			[]Task{},
			[]string{"global: timeout 1h0m0s must be less than interval 1h0m0s"},
		},
		{
			"timeout exceeds interval",
			[]pipeline.Run{{Leaderboard: models.GlobalLeaderboard, Timeout: 2 * time.Hour}},
			map[models.Leaderboard]time.Duration{models.GlobalLeaderboard: time.Hour},
			[]Task{},
			[]string{"global: timeout 2h0m0s"},
		},
		{
			"valid tasks kept alongside errors",
			[]pipeline.Run{monthly, global},
			map[models.Leaderboard]time.Duration{models.MonthlyLeaderboard: 30 * time.Minute},
			[]Task{{Run: monthly, Interval: 30 * time.Minute}},
			[]string{"global: no duration mapped"},
		},
		{
			"every error reported",
			[]pipeline.Run{monthly, global, {Leaderboard: models.Leaderboard(88)}},
			map[models.Leaderboard]time.Duration{models.GlobalLeaderboard: time.Minute},
			[]Task{},
			[]string{
				"monthly: no duration mapped",
				"global: duration 1m0s",
				"unknown(88): no duration mapped",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tasks, err := Tasks(tt.runs, tt.intervals)
			if err == nil {
				t.Fatal("err = nil, want error")
			}
			for _, want := range tt.wantErrs {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("err = %q, want it to contain %q", err, want)
				}
			}
			if !slices.Equal(tasks, tt.wantTasks) {
				t.Errorf("tasks = %+v, want %+v", tasks, tt.wantTasks)
			}
		})
	}
}

func TestRun_NoTasks(t *testing.T) {
	t.Run("live context returns nil", func(t *testing.T) {
		if err := Run(t.Context(), newFake(), nil); err != nil {
			t.Errorf("err = %v, want nil", err)
		}
	})

	t.Run("cancelled context returns its error", func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		if err := Run(ctx, newFake(), nil); !errors.Is(err, context.Canceled) {
			t.Errorf("err = %v, want %v", err, context.Canceled)
		}
	})
}

func TestRun_ExecutesImmediatelyThenEveryInterval(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		ex := newFake()
		done := startDaemon(ctx, ex, []Task{task(models.MonthlyLeaderboard, 15*time.Minute)})

		synctest.Wait()
		if got := ex.times(models.MonthlyLeaderboard); !slices.Equal(got, mins(0)) {
			t.Fatalf("after start: executions = %v, want %v", got, mins(0))
		}

		time.Sleep(15*time.Minute - time.Nanosecond)
		synctest.Wait()
		if got := len(ex.times(models.MonthlyLeaderboard)); got != 1 {
			t.Fatalf("just before interval: %d executions, want 1", got)
		}

		time.Sleep(time.Nanosecond + 30*time.Minute)
		synctest.Wait()
		if got := ex.times(models.MonthlyLeaderboard); !slices.Equal(got, mins(0, 15, 30, 45)) {
			t.Errorf("executions = %v, want %v", got, mins(0, 15, 30, 45))
		}

		cancel()
		if err := <-done; !errors.Is(err, context.Canceled) {
			t.Errorf("Run err = %v, want %v", err, context.Canceled)
		}
	})
}

func TestRun_TasksRunOnIndependentSchedules(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		ex := newFake()
		done := startDaemon(ctx, ex, []Task{
			task(models.MonthlyLeaderboard, 15*time.Minute),
			task(models.GlobalLeaderboard, time.Hour),
		})

		time.Sleep(2*time.Hour + time.Nanosecond)
		synctest.Wait()

		if got, want := ex.times(models.MonthlyLeaderboard), mins(0, 15, 30, 45, 60, 75, 90, 105, 120); !slices.Equal(got, want) {
			t.Errorf("monthly executions = %v, want %v", got, want)
		}
		if got, want := ex.times(models.GlobalLeaderboard), mins(0, 60, 120); !slices.Equal(got, want) {
			t.Errorf("global executions = %v, want %v", got, want)
		}

		cancel()
		<-done
	})
}

func TestRun_IntervalStartsAfterExecutionFinishes(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		ex := newFake()
		ex.delay = 5 * time.Minute
		done := startDaemon(ctx, ex, []Task{task(models.MonthlyLeaderboard, 15*time.Minute)})

		time.Sleep(time.Hour + time.Minute)
		synctest.Wait()

		// Each loop is 5m + 15m wait = 20m; we expect no overlap
		if got, want := ex.times(models.MonthlyLeaderboard), mins(0, 20, 40, 60); !slices.Equal(got, want) {
			t.Errorf("executions = %v, want %v", got, want)
		}

		cancel()
		<-done
	})
}

func TestRun_ExecutorErrorsDoNotStopLoop(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		ex := newFake()
		ex.err = errors.New("scrape failed")
		done := startDaemon(ctx, ex, []Task{task(models.GlobalLeaderboard, 15*time.Minute)})

		time.Sleep(30*time.Minute + time.Second)
		synctest.Wait()

		if got, want := ex.times(models.GlobalLeaderboard), mins(0, 15, 30); !slices.Equal(got, want) {
			t.Errorf("executions = %v, want %v", got, want)
		}

		cancel()
		if err := <-done; !errors.Is(err, context.Canceled) {
			t.Errorf("Run err = %v, want %v", err, context.Canceled)
		}
	})
}

func TestRun_StopsAtDeadline(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithTimeout(t.Context(), 40*time.Minute)
		defer cancel()
		ex := newFake()

		err := Run(ctx, ex, []Task{task(models.MonthlyLeaderboard, 15*time.Minute)})
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Errorf("Run err = %v, want %v", err, context.DeadlineExceeded)
		}
		if elapsed := time.Since(ex.start); elapsed != 40*time.Minute {
			t.Errorf("Run returned after %v, want 40m0s", elapsed)
		}
		if got, want := ex.times(models.MonthlyLeaderboard), mins(0, 15, 30); !slices.Equal(got, want) {
			t.Errorf("executions = %v, want %v", got, want)
		}
	})
}

func TestRun_CancelPropagatesToInFlightExecution(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		ex := newFake()
		ex.block = true
		done := startDaemon(ctx, ex, []Task{
			task(models.MonthlyLeaderboard, 15*time.Minute),
			task(models.GlobalLeaderboard, time.Hour),
		})

		// Both executions are stuck in flight, so no further runs are scheduled
		time.Sleep(3 * time.Hour)
		synctest.Wait()
		if got := len(ex.times(models.MonthlyLeaderboard)); got != 1 {
			t.Errorf("monthly: %d executions, want 1", got)
		}
		if got := len(ex.times(models.GlobalLeaderboard)); got != 1 {
			t.Errorf("global: %d executions, want 1", got)
		}

		cancel()
		if err := <-done; !errors.Is(err, context.Canceled) {
			t.Errorf("Run err = %v, want %v", err, context.Canceled)
		}

		ex.mu.Lock()
		defer ex.mu.Unlock()
		if len(ex.ctxErrs) != 2 {
			t.Fatalf("%d executions saw cancellation, want 2", len(ex.ctxErrs))
		}
		for _, err := range ex.ctxErrs {
			if !errors.Is(err, context.Canceled) {
				t.Errorf("execution ctx err = %v, want %v", err, context.Canceled)
			}
		}
	})
}

func TestRun_CancelWhileWaitingReturnsPromptly(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		ex := newFake()
		done := startDaemon(ctx, ex, []Task{task(models.GlobalLeaderboard, time.Hour)})

		time.Sleep(10 * time.Minute)
		cancel()
		if err := <-done; !errors.Is(err, context.Canceled) {
			t.Errorf("Run err = %v, want %v", err, context.Canceled)
		}
		if elapsed := time.Since(ex.start); elapsed != 10*time.Minute {
			t.Errorf("Run returned after %v, want 10m0s", elapsed)
		}
		if got := len(ex.times(models.GlobalLeaderboard)); got != 1 {
			t.Errorf("%d executions, want 1", got)
		}
	})
}
