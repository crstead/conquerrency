// Package retry retries an operation with exponential backoff.
package retry

import (
	"context"
	"time"
)

// Retry calls op up to attempts times until it returns nil, waiting base,
// then 2*base, 4*base, … between attempts. It returns nil on success, the
// last error from op after the final failure, or ctx.Err() if ctx is done
// while waiting.
func Retry(ctx context.Context, attempts int, base time.Duration, op func(ctx context.Context) error) error {
	var err error
	delay := base
	for i := range attempts {
		if i > 0 {
			select {
			case <-time.After(delay):
			case <-ctx.Done():
				return ctx.Err()
			}
			delay *= 2
		}
		if err = op(ctx); err == nil {
			return nil
		}
	}
	return err
}
