package daemon

import (
	"slices"
	"testing"
	"time"

	"watari/internal/backoff"
	"watari/internal/models"
)

func assertConfigEqual(t *testing.T, got, want Config) {
	t.Helper()
	if !slices.Equal(got.Jobs, want.Jobs) || got.Backoff != want.Backoff {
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
		"WATARI_MONTHLY_INTERVAL=90m",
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
	want.Jobs[0].Interval = 90 * time.Minute
	want.Jobs[1].Timeout = 45 * time.Second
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
		"WATARI_BACKOFF_MAX_ATTEMPTS", "WATARI_GLOBAL_TIMEOUT", "WATARI_MONTHLY_INTERVAL",
	}
	if !slices.Equal(report.Overrides, wantApplied) {
		t.Errorf("Applied = %v, want %v", report.Overrides, wantApplied)
	}
}

func TestConfigFromEnv_BlankAndWhitespaceCountAsUnset(t *testing.T) {
	cfg, report, err := ConfigFromEnv(DefaultConfig(), []string{
		"WATARI_MONTHLY_INTERVAL=",
		"WATARI_BACKOFF_FACTOR=   ",
		"WATARI_GLOBAL_TIMEOUT= 45s ", // surrounding whitespace is trimmed
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := DefaultConfig()
	want.Jobs[1].Timeout = 45 * time.Second
	assertConfigEqual(t, cfg, want)
	if !slices.Equal(report.Overrides, []string{"WATARI_GLOBAL_TIMEOUT"}) {
		t.Errorf("Applied = %v", report.Overrides)
	}
}

func TestConfigFromEnv_FirstDuplicateWins(t *testing.T) {
	cfg, _, err := ConfigFromEnv(DefaultConfig(), []string{
		"WATARI_MONTHLY_INTERVAL=3h",
		"WATARI_MONTHLY_INTERVAL=4h",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got := cfg.Jobs[0].Interval; got != 3*time.Hour {
		t.Errorf("interval = %v, want 3h (matching os.LookupEnv)", got)
	}
}

func TestConfigFromEnv_DoesNotMutateBase(t *testing.T) {
	base := DefaultConfig()
	if _, _, err := ConfigFromEnv(base, []string{"WATARI_MONTHLY_INTERVAL=5h"}); err != nil {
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
			[]string{"WATARI_GLOBAL_INTERVAL=2hr"},
			[]string{"WATARI_GLOBAL_INTERVAL:", `unknown unit "hr"`},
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
			"interval typo below floor",
			[]string{"WATARI_MONTHLY_INTERVAL=1s"},
			[]string{"monthly job: interval 1s is below min"},
		},
		{
			"single override breaks cross-field rule with a default",
			[]string{"WATARI_BACKOFF_INITIAL=5m"}, // default max is 1m
			[]string{"backoff: max 1m0s must be >= initial 5m0s"},
		},
		{
			"every problem reported together",
			[]string{
				"WATARI_GLOBAL_INTERVAL=2hr",
				"WATARI_BACKOFF_FACTOR=double",
				"WATARI_BACKOFF_MAX_ATTEMPTS=0",
			},
			[]string{"WATARI_GLOBAL_INTERVAL:", "WATARI_BACKOFF_FACTOR:", "backoff: max attempts"},
		},
		{
			"unknown job name",
			[]string{"WATARI_JOBS=monthly,weekly"},
			[]string{"WATARI_JOBS:", `unknown leaderboard "weekly"`},
		},
		{
			"duplicate job name",
			[]string{"WATARI_JOBS=global,global"},
			[]string{"WATARI_JOBS:", `"global" listed more than once`},
		},
		{
			"job list with no names",
			[]string{"WATARI_JOBS= , ,"},
			[]string{"WATARI_JOBS:", "no leaderboards listed"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg, _, err := ConfigFromEnv(DefaultConfig(), tt.environ)
			assertErrContains(t, err, tt.want)
			if cfg.Jobs != nil {
				t.Errorf("expected zero Config on error, got %+v", cfg)
			}
		})
	}
}

func TestConfigFromEnv_JobsFilterKeepsListedOrder(t *testing.T) {
	cfg, _, err := ConfigFromEnv(DefaultConfig(), []string{
		"WATARI_JOBS= global , monthly ",
		"WATARI_GLOBAL_INTERVAL=3h",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	got := []models.Leaderboard{cfg.Jobs[0].Leaderboard, cfg.Jobs[1].Leaderboard}
	if !slices.Equal(got, []models.Leaderboard{models.GlobalLeaderboard, models.MonthlyLeaderboard}) {
		t.Errorf("job order = %v", got)
	}
	if cfg.Jobs[0].Interval != 3*time.Hour {
		t.Errorf("per-job override lost after filtering: %v", cfg.Jobs[0].Interval)
	}
}

func TestConfigFromEnv_JobsFilterDisablesOthers(t *testing.T) {
	cfg, report, err := ConfigFromEnv(DefaultConfig(), []string{
		"WATARI_JOBS=monthly",
		"WATARI_GLOBAL_INTERVAL=3h", // disabled job's key is still recognised
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(cfg.Jobs) != 1 || cfg.Jobs[0].Leaderboard != models.MonthlyLeaderboard {
		t.Errorf("jobs = %+v, want monthly only", cfg.Jobs)
	}
	if len(report.Unknown) != 0 {
		t.Errorf("Unknown = %v, want none", report.Unknown)
	}
}

func TestConfigFromEnv_ReportsUnknownPrefixedKeys(t *testing.T) {
	_, report, err := ConfigFromEnv(DefaultConfig(), []string{
		"WATARI_MONTLY_INTERVAL=5h", // typo
		"WATARI_DEBUG=",             // unknown even when blank
		"WATARI_MONTHLY_INTERVAL=2h",
		"HOME=/home/x", // non-prefixed vars are never reported
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := []string{"WATARI_DEBUG", "WATARI_MONTLY_INTERVAL"}
	if !slices.Equal(report.Unknown, want) {
		t.Errorf("Unknown = %v, want %v", report.Unknown, want)
	}
}

func TestConfigFromEnv_ReportReturnedOnError(t *testing.T) {
	_, report, err := ConfigFromEnv(DefaultConfig(), []string{
		"WATARI_MONTHLY_INTERVAL=bad",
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
		{envJobInterval(models.MonthlyLeaderboard), "WATARI_MONTHLY_INTERVAL"},
		{envJobTimeout(models.MonthlyLeaderboard), "WATARI_MONTHLY_TIMEOUT"},
		{envJobInterval(models.GlobalLeaderboard), "WATARI_GLOBAL_INTERVAL"},
		{envJobTimeout(models.GlobalLeaderboard), "WATARI_GLOBAL_TIMEOUT"},
	} {
		if tt.got != tt.want {
			t.Errorf("key = %q, want %q", tt.got, tt.want)
		}
	}
}
