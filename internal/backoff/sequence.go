package backoff

import (
	"math/rand/v2"
	"time"
)

// Sequence is the per-loop state of a Policy; not safe for concurrent use
type Sequence struct {
	policy Policy
	target time.Duration // exponential delay before jitter
	prev   time.Duration // last wait returned (needed for [Decorrelated] jitter)
}

// Next returns how long to wait before the next attempt
func (seq *Sequence) Next() time.Duration {
	var wait time.Duration
	switch seq.policy.Jitter {
	case None:
		wait = seq.target
	case Full:
		wait = rand.N(seq.target + 1)
	case Decorrelated:
		// prev >= Initial always holds, so the range is never empty
		wait = min(seq.policy.Max, seq.policy.Initial+rand.N(3*seq.prev-seq.policy.Initial+1))
	default: // Equal
		wait = seq.target/2 + rand.N(seq.target/2+1)
	}

	seq.prev = wait
	seq.target = min(seq.policy.Max, time.Duration(float64(seq.target)*seq.policy.Factor))
	return wait
}
