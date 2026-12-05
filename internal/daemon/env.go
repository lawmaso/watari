package daemon

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"watari/internal/backoff"
	"watari/internal/models"
)

// Namespace prefix for all configurable daemon settings
const EnvPrefix = "WATARI_"

// Backoff env variables
const (
	envJobs               = EnvPrefix + "JOBS"
	envBackoffInitial     = EnvPrefix + "BACKOFF_INITIAL"
	envBackoffMax         = EnvPrefix + "BACKOFF_MAX"
	envBackoffFactor      = EnvPrefix + "BACKOFF_FACTOR"
	envBackoffMaxAttempts = EnvPrefix + "BACKOFF_MAX_ATTEMPTS"
	envBackoffJitter      = EnvPrefix + "BACKOFF_JITTER"
)

// Per-job keys are derived from the leaderboard's DB kind, so a new
// leaderboard in DefaultConfig gets its own variables automatically.
func envJobInterval(lb models.Leaderboard) string { return envJobKey(lb, "INTERVAL") }
func envJobTimeout(lb models.Leaderboard) string  { return envJobKey(lb, "TIMEOUT") }

func envJobKey(lb models.Leaderboard, field string) string {
	return EnvPrefix + strings.ToUpper(lb.DBKind()) + "_" + field
}

// EnvReport describes how the environment changed the base config.
type EnvReport struct {
	Overrides []string // WATARI_* keys whose value overwrite the base config
	Unknown   []string // WATARI_* keys that match no setting
}

// Overlays WATARI_* settings from the evinronment onto base, then
// validates the merged result.
//
// Unset or blank variables keep the base value. Any malformed
// or failed validation is an error; values never silently fall back
// for environmental determinisim
func ConfigFromEnv(base Config, environ []string) (Config, EnvReport, error) {
	p := envParser{vars: parseEnviron(environ)}

	// deep copy of passed base config
	cfg := Config{
		Jobs:    slices.Clone(base.Jobs), // convert jobs to deep copy
		Backoff: base.Backoff,            // already a deep copy
	}

	for i := range cfg.Jobs {
		lb := cfg.Jobs[i].Leaderboard
		p.duration(envJobInterval(lb), &cfg.Jobs[i].Interval)
		p.duration(envJobTimeout(lb), &cfg.Jobs[i].Timeout)
	}

	p.duration(envBackoffInitial, &cfg.Backoff.Initial)
	p.duration(envBackoffMax, &cfg.Backoff.Max)
	p.float(envBackoffFactor, &cfg.Backoff.Factor)
	p.int(envBackoffMaxAttempts, &cfg.Backoff.MaxAttempts)
	p.jitter(envBackoffJitter, &cfg.Backoff.Jitter)
	p.jobs(envJobs, &cfg.Jobs)

	report := EnvReport{Overrides: p.overrides}
	for key := range p.vars {
		if strings.HasPrefix(key, EnvPrefix) && !slices.Contains(p.parsed, key) {
			report.Unknown = append(report.Unknown, key)
		}
	}

	slices.Sort(report.Overrides)
	slices.Sort(report.Unknown)

	errs := p.errs
	if err := cfg.Validate(); err != nil {
		errs = append(errs, err)
	}

	if err := errors.Join(errs...); err != nil {
		return Config{}, report, err
	}
	return cfg, report, nil
}

// Turns environment KEY=value pairs into a map; first
// occurrence of a key takes precendence (matches os.LookupEnv)
func parseEnviron(environ []string) map[string]string {
	vars := make(map[string]string, len(environ))
	for _, kv := range environ {
		k, v, ok := strings.Cut(kv, "=")
		if !ok {
			continue
		}
		if _, dup := vars[k]; !dup {
			vars[k] = v
		}
	}
	return vars
}

type envParser struct {
	vars      map[string]string // all vars in the environment
	parsed    []string          // keys the parser was given
	overrides []string          // successfully overwritten keys
	errs      []error           // accumulated parse errors
}

// Returns the trimmed value of key; blank counts as unset so
// empty placeholders keep the defaults
func (p *envParser) get(key string) (string, bool) {
	p.parsed = append(p.parsed, key)
	v := strings.TrimSpace(p.vars[key])
	return v, v != ""
}

func (p *envParser) fail(key string, err error) {
	p.errs = append(p.errs, fmt.Errorf("%s: %w", key, err))
}

func (p *envParser) duration(key string, ptr *time.Duration) {
	v, ok := p.get(key)
	if !ok {
		return
	}

	d, err := time.ParseDuration(v)
	if err != nil {
		p.fail(key, err)
		return
	}

	*ptr = d
	p.overrides = append(p.overrides, key)
}

func (p *envParser) float(key string, ptr *float64) {
	v, ok := p.get(key)
	if !ok {
		return
	}

	f, err := strconv.ParseFloat(v, 64)
	if err != nil {
		p.fail(key, err)
		return
	}

	*ptr = f
	p.overrides = append(p.overrides, key)
}

func (p *envParser) int(key string, ptr *int) {
	v, ok := p.get(key)
	if !ok {
		return
	}

	n, err := strconv.Atoi(v)
	if err != nil {
		p.fail(key, err)
		return
	}

	*ptr = n
	p.overrides = append(p.overrides, key)
}

func (p *envParser) jitter(key string, ptr *backoff.Jitter) {
	v, ok := p.get(key)
	if !ok {
		return
	}

	j, err := backoff.ParseJitter(v)
	if err != nil {
		p.fail(key, err)
		return
	}

	*ptr = j
	p.overrides = append(p.overrides, key)
}

// Narrows ptr to the comma-separated leaderboard kinds in key
func (p *envParser) jobs(key string, ptr *[]Job) {
	v, ok := p.get(key)
	if !ok {
		return
	}

	var (
		selected []Job
		errs     []error
		seen     = map[models.Leaderboard]bool{}
	)

	for name := range strings.SplitSeq(v, ",") {
		name = strings.TrimSpace(name)
		if name == "" {
			continue
		}
		lb, err := models.ParseLeaderboard(name)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		if seen[lb] {
			errs = append(errs, fmt.Errorf("%q listed more than once", name))
			continue
		}
		seen[lb] = true

		i := slices.IndexFunc(*ptr, func(j Job) bool { return j.Leaderboard == lb })
		if i < 0 {
			errs = append(errs, fmt.Errorf("no job defined for %q", name))
			continue
		}
		selected = append(selected, (*ptr)[i])
	}

	if len(selected) == 0 && len(errs) == 0 {
		errs = append(errs, fmt.Errorf("no leaderboards listed in %q", v))
	}
	if len(errs) > 0 {
		p.fail(key, errors.Join(errs...))
		return
	}

	*ptr = selected
	p.overrides = append(p.overrides, key)
}
