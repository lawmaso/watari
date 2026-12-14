package pipeline

import (
	"math"
	"strings"
	"testing"
	"time"

	"watari/internal/models"
)

func TestDefaultConfig_IsValid(t *testing.T) {
	if err := DefaultConfig().Validate(); err != nil {
		t.Fatalf("DefaultConfig() is invalid: %v", err)
	}
}

func TestDefaultConfig_ReturnsIndependentCopies(t *testing.T) {
	a := DefaultConfig()
	a.Runs[0].Timeout = time.Nanosecond
	if b := DefaultConfig(); b.Runs[0].Timeout == time.Nanosecond {
		t.Fatal("mutating one DefaultConfig() leaked into the next")
	}
}

func TestValidate(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*Config)
		want   []string // substrings expected in the error; nil = valid
	}{
		{"defaults", func(*Config) {}, nil},
		{"no runs", func(c *Config) { c.Runs = nil }, []string{"no runs configured"}},
		{
			"duplicate run",
			func(c *Config) { c.Runs = append(c.Runs, c.Runs[0]) },
			[]string{"monthly run: configured more than once"},
		},
		{
			"unknown leaderboard",
			func(c *Config) { c.Runs[0].Leaderboard = models.Leaderboard(99) },
			[]string{"unknown leaderboard"},
		},
		{
			"zero timeout",
			func(c *Config) { c.Runs[1].Timeout = 0 },
			[]string{"global run: timeout must be a positive real"},
		},
		{
			"negative timeout",
			func(c *Config) { c.Runs[0].Timeout = -time.Second },
			[]string{"monthly run: timeout must be a positive real"},
		},
		{
			"zero initial backoff",
			func(c *Config) { c.Backoff.Initial = 0 },
			[]string{"backoff: initial must be positive"},
		},
		{
			"max below initial",
			func(c *Config) { c.Backoff.Initial, c.Backoff.Max = time.Minute, time.Second },
			[]string{"backoff: max 1s must be >= initial 1m0s"},
		},
		{
			"max above limit",
			func(c *Config) { c.Backoff.Max = 2 * time.Hour },
			[]string{"backoff: max 2h0m0s exceeds limit"},
		},
		{"factor below 1", func(c *Config) { c.Backoff.Factor = 0.5 }, []string{"backoff: factor"}},
		{"factor above limit", func(c *Config) { c.Backoff.Factor = 11 }, []string{"backoff: factor"}},
		{"factor NaN", func(c *Config) { c.Backoff.Factor = math.NaN() }, []string{"backoff: factor"}},
		{"factor +Inf", func(c *Config) { c.Backoff.Factor = math.Inf(1) }, []string{"backoff: factor"}},
		{"factor exactly 1", func(c *Config) { c.Backoff.Factor = 1 }, nil},
		{
			"zero max attempts",
			func(c *Config) { c.Backoff.MaxAttempts = 0 },
			[]string{"backoff: max attempts must be >= 1"},
		},
		{
			"reports every problem at once",
			func(c *Config) {
				c.Runs[0].Timeout = 0
				c.Backoff.Factor = 0
				c.Backoff.MaxAttempts = -1
			},
			[]string{"monthly run: timeout", "backoff: factor", "backoff: max attempts"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := DefaultConfig()
			tt.mutate(&cfg)
			assertErrContains(t, cfg.Validate(), tt.want)
		})
	}
}

// assertErrContains fails unless err is nil when want is empty, or err's
// message contains every substring in want.
func assertErrContains(t *testing.T, err error, want []string) {
	t.Helper()
	if len(want) == 0 {
		if err != nil {
			t.Fatalf("unexpected err: %v", err)
		}
		return
	}
	if err == nil {
		t.Fatalf("expected err containing %q, got nil", want)
	}
	for _, w := range want {
		if !strings.Contains(err.Error(), w) {
			t.Errorf("err missing %q:\n%v", w, err)
		}
	}
}
