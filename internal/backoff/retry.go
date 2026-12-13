package backoff

import (
	"context"
	"fmt"
	"log/slog"
	"time"
)

// Retry calls fn until it succeeds, ctx is done, or p.MaxAttempts is reached,
// waiting between attempts per p. op labels log lines and the returned error
func Retry(
	ctx context.Context, p Policy, log *slog.Logger,
	op string, fn func(context.Context) error,
) error {
	// fresh state per call; p is shared read-only across jobs
	delays := p.Start()

	for attempt := 1; ; attempt++ {
		err := fn(ctx)

		// fn succeeded; no more attempts needed
		if err == nil {
			return nil
		}

		// shutting down; don't retry again
		if ctxErr := ctx.Err(); ctxErr != nil {
			return fmt.Errorf("%s: %w", op, ctxErr)
		}

		// exhausted retry attempts
		if attempt >= p.MaxAttempts {
			return fmt.Errorf("%s: gave up after %d attempts: %w", op, attempt, err)
		}

		wait := delays.Next()
		log.Warn(
			"attempt failed, backing off", "op",
			op, "attempt", attempt, "retry_in", wait,
			"err", err,
		)

		t := time.NewTimer(wait)
		select {
		case <-ctx.Done():
			t.Stop()
			return fmt.Errorf("%s: %w", op, ctx.Err())
		case <-t.C:
		}
	}
}
