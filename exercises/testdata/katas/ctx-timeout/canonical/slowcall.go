// Package slowcall gives up on slow calls.
package slowcall

import (
	"context"
	"time"
)

// Call runs slow and returns its result, unless timeout passes or ctx is
// done first: then it returns 0 and the error of the context that ended
// it, without waiting for slow to finish.
func Call(ctx context.Context, timeout time.Duration, slow func() (int, error)) (int, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	type result struct {
		v   int
		err error
	}
	done := make(chan result, 1)
	go func() {
		v, err := slow()
		done <- result{v, err}
	}()

	select {
	case r := <-done:
		return r.v, r.err
	case <-ctx.Done():
		return 0, ctx.Err()
	}
}
