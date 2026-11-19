// Package ratelimit limits how often something may happen.
package ratelimit

import (
	"context"
	"time"
)

// Limiter lets at most n calls of Wait through in any span of time per long.
type Limiter struct {
	tokens chan struct{}
	per    time.Duration
}

// New returns a Limiter allowing n calls per interval per; n is at least 1
// and per is positive.
func New(n int, per time.Duration) *Limiter {
	l := &Limiter{tokens: make(chan struct{}, n), per: per}
	for range n {
		l.tokens <- struct{}{}
	}
	return l
}

// Wait blocks until the call can go through without breaking the limit,
// then returns nil. If ctx is done first, it returns ctx.Err() and the call
// doesn't count.
func (l *Limiter) Wait(ctx context.Context) error {
	select {
	case <-l.tokens:
		time.AfterFunc(l.per, func() { l.tokens <- struct{}{} })
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
