package backoff

import (
	"fmt"
	"strings"
)

// Jitter picks how a Sequence randomizes its waits
//
// Strategies follow this [AWS architecture blog](https://aws.amazon.com/blogs/architecture/exponential-backoff-and-jitter/). Given the
// exponential target d (Initial * Factor^n, capped at Max):
type Jitter int

const (
	// d/2 + random in [0, d/2]; keeps some spread without near-instant retries
	Equal Jitter = iota

	// exactly d; deterministic, so concurrent clients retry in lockstep
	None

	// random in [0, d]; widest spread, but can retry almost immediately
	Full

	// random in [Initial, 3*prev], capped at Max; ignores Factor and d, growth
	// comes from each wait being drawn relative to the last one
	Decorrelated
)

var jitterNames = [...]string{
	Equal:        "equal",
	None:         "none",
	Full:         "full",
	Decorrelated: "decorrelated",
}

func (j Jitter) valid() bool { return j >= 0 && int(j) < len(jitterNames) }

func (j Jitter) String() string {
	if !j.valid() {
		return fmt.Sprintf("Jitter(%d)", int(j))
	}
	return jitterNames[j]
}

// ParseJitter returns the Jitter named s, the inverse of [Jitter.String]
func ParseJitter(s string) (Jitter, error) {
	for j, name := range jitterNames {
		if s == name {
			return Jitter(j), nil
		}
	}
	return 0, fmt.Errorf("unknown jitter %q (want one of %s)", s, strings.Join(jitterNames[:], ", "))
}
