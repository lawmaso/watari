// Package backoff computes the waits between retry attempts
//
// A [Policy] is immutable configuration that can be shared freely. Each retry
// loop calls [Policy.Start] to get its own [Sequence], which holds the state
// that changes between attempts
package backoff

import (
	"errors"
	"fmt"
	"time"
)

// Upper bounds for backoffs
const (
	MaxBackoff       = 1 * time.Hour
	MaxBackoffFactor = 10
)

// Retry configuration; safe to share across goroutines
type Policy struct {
	Initial     time.Duration
	Factor      float64
	Max         time.Duration
	MaxAttempts int
	Jitter      Jitter // zero value is [Equal]
}

// Start returns a fresh Sequence of waits for one retry loop
func (p Policy) Start() *Sequence {
	return &Sequence{policy: p, target: p.Initial, prev: p.Initial}
}

// Validate reports every problem with p, joined into one error
func (p Policy) Validate() error {
	var errs []error

	// Sequence only ever multiplies the target, so 0 would retry with no wait at all
	if p.Initial <= 0 {
		errs = append(errs, fmt.Errorf("backoff: initial must be positive, got %v", p.Initial))
	}
	if p.Max < p.Initial {
		errs = append(errs, fmt.Errorf(
			"backoff: max %v must be >= initial %v", p.Max, p.Initial,
		))
	}
	// Bounding max and factor keeps Sequence.Next's float->Duration conversion
	// (and Decorrelated's 3*prev) from overflowing into a negative delay, which
	// would panic in rand.N
	if p.Max > MaxBackoff {
		errs = append(errs, fmt.Errorf("backoff: max %v exceeds limit %v", p.Max, MaxBackoff))
	}
	// Negated form also rejects NaN
	if !(p.Factor >= 1 && p.Factor <= MaxBackoffFactor) {
		errs = append(errs, fmt.Errorf(
			"backoff: factor must be between 1 and %v, got %v", MaxBackoffFactor, p.Factor,
		))
	}
	if p.MaxAttempts < 1 {
		errs = append(errs, fmt.Errorf("backoff: max attempts must be >= 1, got %d", p.MaxAttempts))
	}
	if !p.Jitter.valid() {
		errs = append(errs, fmt.Errorf("backoff: unknown jitter %d", int(p.Jitter)))
	}

	return errors.Join(errs...)
}
