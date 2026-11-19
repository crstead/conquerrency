// Package ratelimit limits how often something may happen.
package ratelimit

import (
	"context"
	"time"
)

// Limiter lets at most n calls of Wait through in any span of time per long.
type Limiter struct {
}

// New returns a Limiter allowing n calls per interval per; n is at least 1
// and per is positive.
func New(n int, per time.Duration) *Limiter {
	return &Limiter{}
}

// Wait blocks until the call can go through without breaking the limit,
// then returns nil. If ctx is done first, it returns ctx.Err() and the call
// doesn't count.
func (l *Limiter) Wait(ctx context.Context) error {
	return nil
}
