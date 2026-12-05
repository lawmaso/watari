package backoff

import (
	"testing"
	"time"
)

// Jitter is random, so bounds are checked over many runs instead of exact values
const rounds = 1000

func testPolicy(j Jitter) Policy {
	return Policy{
		Initial:     time.Second,
		Max:         4 * time.Second,
		Factor:      2,
		MaxAttempts: 6,
		Jitter:      j,
	}
}

// Pre-jitter targets for testPolicy: doubling from Initial, capped at Max
var targets = []time.Duration{
	1 * time.Second,
	2 * time.Second,
	4 * time.Second,
	4 * time.Second,
	4 * time.Second,
}

func TestSequence_None(t *testing.T) {
	seq := testPolicy(None).Start()
	for i, want := range targets {
		if got := seq.Next(); got != want {
			t.Errorf("wait %d = %v, want %v", i, got, want)
		}
	}
}

func TestSequence_BoundedByTarget(t *testing.T) {
	tests := []struct {
		jitter Jitter
		lower  func(target time.Duration) time.Duration
	}{
		{Full, func(time.Duration) time.Duration { return 0 }},
		{Equal, func(d time.Duration) time.Duration { return d / 2 }},
	}

	for _, tt := range tests {
		t.Run(tt.jitter.String(), func(t *testing.T) {
			t.Parallel()
			for range rounds {
				seq := testPolicy(tt.jitter).Start()
				for i, d := range targets {
					got, lo := seq.Next(), tt.lower(d)
					if got < lo || got > d {
						t.Fatalf("wait %d = %v, want in [%v, %v]", i, got, lo, d)
					}
				}
			}
		})
	}
}

func TestSequence_Decorrelated(t *testing.T) {
	p := testPolicy(Decorrelated)
	for range rounds {
		seq := p.Start()
		prev := p.Initial
		for i := range 10 {
			got := seq.Next()
			hi := min(p.Max, 3*prev)
			if got < p.Initial || got > hi {
				t.Fatalf("wait %d = %v, want in [%v, %v] (prev %v)", i, got, p.Initial, hi, prev)
			}
			prev = got
		}
	}
}

// Without spread, jitter isn't doing its job; catches a strategy that
// accidentally returns a constant
func TestSequence_RandomStrategiesSpread(t *testing.T) {
	for _, j := range []Jitter{Equal, Full, Decorrelated} {
		t.Run(j.String(), func(t *testing.T) {
			t.Parallel()
			seen := make(map[time.Duration]bool)
			for range rounds {
				seen[testPolicy(j).Start().Next()] = true
			}
			if len(seen) < 10 {
				t.Errorf("first wait took %d distinct values over %d runs, want spread", len(seen), rounds)
			}
		})
	}
}

// Each Start must begin from Initial, regardless of other sequences
func TestPolicy_StartIsIndependent(t *testing.T) {
	p := testPolicy(None)

	a := p.Start()
	for range 3 {
		a.Next()
	}

	if got := p.Start().Next(); got != p.Initial {
		t.Errorf("new sequence first wait = %v, want %v", got, p.Initial)
	}
	if got := a.Next(); got != p.Max {
		t.Errorf("advanced sequence wait = %v, want %v", got, p.Max)
	}
}

func TestPolicy_ZeroJitterIsEqual(t *testing.T) {
	var p Policy
	if p.Jitter != Equal {
		t.Errorf("zero Jitter = %v, want %v", p.Jitter, Equal)
	}
}

func TestPolicy_Validate(t *testing.T) {
	valid := testPolicy(Equal)
	if err := valid.Validate(); err != nil {
		t.Fatalf("valid policy: %v", err)
	}

	for _, j := range []Jitter{-1, Decorrelated + 1} {
		p := valid
		p.Jitter = j
		if err := p.Validate(); err == nil {
			t.Errorf("Jitter(%d) passed validation, want error", int(j))
		}
	}
}

func TestJitter_String(t *testing.T) {
	tests := map[Jitter]string{
		Equal:            "equal",
		None:             "none",
		Full:             "full",
		Decorrelated:     "decorrelated",
		Decorrelated + 1: "Jitter(4)",
	}
	for j, want := range tests {
		if got := j.String(); got != want {
			t.Errorf("Jitter(%d).String() = %q, want %q", int(j), got, want)
		}
	}
}

func TestParseJitter(t *testing.T) {
	for _, j := range []Jitter{Equal, None, Full, Decorrelated} {
		got, err := ParseJitter(j.String())
		if err != nil || got != j {
			t.Errorf("ParseJitter(%q) = %v, %v, want %v", j.String(), got, err, j)
		}
	}

	for _, s := range []string{"", "Full", "exponential"} {
		if _, err := ParseJitter(s); err == nil {
			t.Errorf("ParseJitter(%q) succeeded, want error", s)
		}
	}
}
