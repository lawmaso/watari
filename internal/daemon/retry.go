package daemon

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"watari/internal/backoff"
)

// Calls a function fn, waiting between attempts per [backoff.Policy] p
func retry(
	ctx context.Context, p backoff.Policy, log *slog.Logger,
	op string, fn func(context.Context) error,
) error {
	// fresh state per call; p is shared read-only across jobs
	delays := p.Start()

	for attempt := 1; ; attempt++ {
		err := fn(ctx)

		// Function fn returned no error; no more attempts needed
		if err == nil {
			return nil
		}

		// Shutting down; don't retry anymore
		if ctxErr := ctx.Err(); ctxErr != nil {
			return fmt.Errorf("%s: %w", op, ctxErr)
		}

		// Ran out of retry attempts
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
