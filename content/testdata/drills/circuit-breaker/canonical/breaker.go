// Package breaker stops calling a failing dependency for a while.
package breaker

import (
	"errors"
	"sync"
	"time"
)

// ErrOpen is returned by Call, without running f, while the breaker is
// open or a trial call is in flight.
var ErrOpen = errors.New("breaker: circuit open")

type state int

const (
	closed state = iota
	open
	halfOpen
)

// Breaker is a circuit breaker. It is safe for concurrent use.
type Breaker struct {
	threshold int
	coolDown  time.Duration

	mu       sync.Mutex
	state    state
	failures int       // consecutive failures while closed
	openedAt time.Time // when the breaker last opened
}

// New returns a closed Breaker that opens after threshold failures in a
// row and lets a trial call through once coolDown has passed.
func New(threshold int, coolDown time.Duration) *Breaker {
	return &Breaker{threshold: threshold, coolDown: coolDown}
}

// Call runs f and returns its error, unless the breaker refuses, in which
// case it returns ErrOpen without running f.
func (b *Breaker) Call(f func() error) error {
	b.mu.Lock()
	trial := false
	switch b.state {
	case open:
		if time.Since(b.openedAt) < b.coolDown {
			b.mu.Unlock()
			return ErrOpen
		}
		b.state = halfOpen
		trial = true
	case halfOpen:
		b.mu.Unlock()
		return ErrOpen
	}
	b.mu.Unlock()

	err := f()

	b.mu.Lock()
	defer b.mu.Unlock()
	switch {
	case trial && err != nil:
		b.trip()
	case trial:
		b.state, b.failures = closed, 0
	case b.state != closed:
		// Started while closed, but the breaker has moved on.
	case err != nil:
		b.failures++
		if b.failures >= b.threshold {
			b.trip()
		}
	default:
		b.failures = 0
	}
	return err
}

// trip opens the breaker; b.mu must be held.
func (b *Breaker) trip() {
	b.state, b.openedAt = open, time.Now()
}
