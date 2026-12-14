package pipeline

import (
	"slices"
	"testing"
	"time"

	"watari/internal/backoff"
	"watari/internal/models"
)

func assertConfigEqual(t *testing.T, got, want Config) {
	t.Helper()
	if !slices.Equal(got.Runs, want.Runs) || got.Backoff != want.Backoff {
		t.Errorf("config mismatch:\n got  %+v\n want %+v", got, want)
	}
}

func TestConfigFromEnv_EmptyEnvKeepsDefaults(t *testing.T) {
	cfg, report, err := ConfigFromEnv(DefaultConfig(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	assertConfigEqual(t, cfg, DefaultConfig())
	if len(report.Overrides) != 0 || len(report.Unknown) != 0 {
		t.Errorf("expected empty report, got %+v", report)
	}
}

func TestConfigFromEnv_OverridesOnlySetFields(t *testing.T) {
	cfg, report, err := ConfigFromEnv(DefaultConfig(), []string{
		"WATARI_MONTHLY_TIMEOUT=90s",
		"WATARI_GLOBAL_TIMEOUT=45s",
		"WATARI_BACKOFF_INITIAL=2s",
		"WATARI_BACKOFF_MAX=30s",
		"WATARI_BACKOFF_FACTOR=1.5",
		"WATARI_BACKOFF_MAX_ATTEMPTS=6",
		"WATARI_BACKOFF_JITTER=decorrelated",

		// non-prefixed vars should be left alone
		"DATABASE_URL=postgres://watari:watari@prod_db",
		"TEST_DATABASE_URL=postgres://watari:watari@test_db",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	want := DefaultConfig()
	want.Runs[0].Timeout = 90 * time.Second
	want.Runs[1].Timeout = 45 * time.Second
	want.Backoff = backoff.Policy{
		Initial:     2 * time.Second,
		Max:         30 * time.Second,
		Factor:      1.5,
		MaxAttempts: 6,
		Jitter:      backoff.Decorrelated,
	}
	assertConfigEqual(t, cfg, want)

	wantApplied := []string{
		"WATARI_BACKOFF_FACTOR", "WATARI_BACKOFF_INITIAL", "WATARI_BACKOFF_JITTER", "WATARI_BACKOFF_MAX",
		"WATARI_BACKOFF_MAX_ATTEMPTS", "WATARI_GLOBAL_TIMEOUT", "WATARI_MONTHLY_TIMEOUT",
	}
	if !slices.Equal(report.Overrides, wantApplied) {
		t.Errorf("Applied = %v, want %v", report.Overrides, wantApplied)
	}
}

func TestConfigFromEnv_BlankAndWhitespaceCountAsUnset(t *testing.T) {
	cfg, report, err := ConfigFromEnv(DefaultConfig(), []string{
		"WATARI_MONTHLY_TIMEOUT=",
		"WATARI_BACKOFF_FACTOR=   ",
		"WATARI_GLOBAL_TIMEOUT= 45s ", // surrounding whitespace is trimmed
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := DefaultConfig()
	want.Runs[1].Timeout = 45 * time.Second
	assertConfigEqual(t, cfg, want)
	if !slices.Equal(report.Overrides, []string{"WATARI_GLOBAL_TIMEOUT"}) {
		t.Errorf("Applied = %v", report.Overrides)
	}
}

func TestConfigFromEnv_FirstDuplicateWins(t *testing.T) {
	cfg, _, err := ConfigFromEnv(DefaultConfig(), []string{
		"WATARI_MONTHLY_TIMEOUT=3m",
		"WATARI_MONTHLY_TIMEOUT=4m",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got := cfg.Runs[0].Timeout; got != 3*time.Minute {
		t.Errorf("timeout = %v, want 3m (matching os.LookupEnv)", got)
	}
}

func TestConfigFromEnv_DoesNotMutateBase(t *testing.T) {
	base := DefaultConfig()
	if _, _, err := ConfigFromEnv(base, []string{"WATARI_MONTHLY_TIMEOUT=5m"}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	assertConfigEqual(t, base, DefaultConfig())
}

func TestConfigFromEnv_Errors(t *testing.T) {
	tests := []struct {
		name    string
		environ []string
		want    []string
	}{
		{
			"bad duration unit",
			[]string{"WATARI_GLOBAL_TIMEOUT=2hr"},
			[]string{"WATARI_GLOBAL_TIMEOUT:", `unknown unit "hr"`},
		},
		{
			"bare number duration is ambiguous",
			[]string{"WATARI_MONTHLY_TIMEOUT=30"},
			[]string{"WATARI_MONTHLY_TIMEOUT:", "missing unit"},
		},
		{
			"non-numeric factor",
			[]string{"WATARI_BACKOFF_FACTOR=double"},
			[]string{"WATARI_BACKOFF_FACTOR:", "invalid syntax"},
		},
		{
			"NaN factor parses but fails validation",
			[]string{"WATARI_BACKOFF_FACTOR=NaN"},
			[]string{"backoff: factor"},
		},
		{
			"fractional max attempts",
			[]string{"WATARI_BACKOFF_MAX_ATTEMPTS=2.5"},
			[]string{"WATARI_BACKOFF_MAX_ATTEMPTS:", "invalid syntax"},
		},
		{
			"unknown jitter",
			[]string{"WATARI_BACKOFF_JITTER=random"},
			[]string{"WATARI_BACKOFF_JITTER:", `unknown jitter "random"`},
		},
		{
			"negative timeout parses but fails validation",
			[]string{"WATARI_MONTHLY_TIMEOUT=-1s"},
			[]string{"monthly run: timeout must be a positive real"},
		},
		{
			"removed interval key is unknown, not an error",
			[]string{"WATARI_MONTHLY_INTERVAL=bad", "WATARI_BACKOFF_MAX_ATTEMPTS=0"},
			[]string{"backoff: max attempts"},
		},
		{
			"single override breaks cross-field rule with a default",
			[]string{"WATARI_BACKOFF_INITIAL=5m"}, // default max is 1m
			[]string{"backoff: max 1m0s must be >= initial 5m0s"},
		},
		{
			"every problem reported together",
			[]string{
				"WATARI_GLOBAL_TIMEOUT=2hr",
				"WATARI_BACKOFF_FACTOR=double",
				"WATARI_BACKOFF_MAX_ATTEMPTS=0",
			},
			[]string{"WATARI_GLOBAL_TIMEOUT:", "WATARI_BACKOFF_FACTOR:", "backoff: max attempts"},
		},
		{
			"unknown run name",
			[]string{"WATARI_RUNS=monthly,weekly"},
			[]string{"WATARI_RUNS:", `unknown leaderboard "weekly"`},
		},
		{
			"duplicate run name",
			[]string{"WATARI_RUNS=global,global"},
			[]string{"WATARI_RUNS:", `"global" listed more than once`},
		},
		{
			"run list with no names",
			[]string{"WATARI_RUNS= , ,"},
			[]string{"WATARI_RUNS:", "no leaderboards listed"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg, _, err := ConfigFromEnv(DefaultConfig(), tt.environ)
			assertErrContains(t, err, tt.want)
			if cfg.Runs != nil {
				t.Errorf("expected zero Config on error, got %+v", cfg)
			}
		})
	}
}

func TestConfigFromEnv_JobsFilterKeepsListedOrder(t *testing.T) {
	cfg, _, err := ConfigFromEnv(DefaultConfig(), []string{
		"WATARI_RUNS= global , monthly ",
		"WATARI_GLOBAL_TIMEOUT=3m",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	got := []models.Leaderboard{cfg.Runs[0].Leaderboard, cfg.Runs[1].Leaderboard}
	if !slices.Equal(got, []models.Leaderboard{models.GlobalLeaderboard, models.MonthlyLeaderboard}) {
		t.Errorf("run order = %v", got)
	}
	if cfg.Runs[0].Timeout != 3*time.Minute {
		t.Errorf("per-run override lost after filtering: %v", cfg.Runs[0].Timeout)
	}
}

func TestConfigFromEnv_JobsFilterDisablesOthers(t *testing.T) {
	cfg, report, err := ConfigFromEnv(DefaultConfig(), []string{
		"WATARI_RUNS=monthly",
		"WATARI_GLOBAL_TIMEOUT=3m", // disabled run's key is still recognised
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(cfg.Runs) != 1 || cfg.Runs[0].Leaderboard != models.MonthlyLeaderboard {
		t.Errorf("runs = %+v, want monthly only", cfg.Runs)
	}
	if len(report.Unknown) != 0 {
		t.Errorf("Unknown = %v, want none", report.Unknown)
	}
}

func TestConfigFromEnv_ReportsUnknownPrefixedKeys(t *testing.T) {
	_, report, err := ConfigFromEnv(DefaultConfig(), []string{
		"WATARI_MONTLY_TIMEOUT=5m", // typo
		"WATARI_DEBUG=",            // unknown even when blank
		"WATARI_MONTHLY_TIMEOUT=2m",
		"HOME=/home/x", // non-prefixed vars are never reported
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := []string{"WATARI_DEBUG", "WATARI_MONTLY_TIMEOUT"}
	if !slices.Equal(report.Unknown, want) {
		t.Errorf("Unknown = %v, want %v", report.Unknown, want)
	}
}

func TestConfigFromEnv_ReportReturnedOnError(t *testing.T) {
	_, report, err := ConfigFromEnv(DefaultConfig(), []string{
		"WATARI_MONTHLY_TIMEOUT=bad",
		"WATARI_TYPO=1",
	})
	if err == nil {
		t.Fatal("expected error")
	}
	if !slices.Equal(report.Unknown, []string{"WATARI_TYPO"}) {
		t.Errorf("Unknown = %v; unknown keys must surface even when config is invalid", report.Unknown)
	}
}

func TestConfigFromEnv_KeysFollowLeaderboardKind(t *testing.T) {
	for _, tt := range []struct {
		got, want string
	}{
		{envRunTimeout(models.MonthlyLeaderboard), "WATARI_MONTHLY_TIMEOUT"},
		{envRunTimeout(models.GlobalLeaderboard), "WATARI_GLOBAL_TIMEOUT"},
	} {
		if tt.got != tt.want {
			t.Errorf("key = %q, want %q", tt.got, tt.want)
		}
	}
}
