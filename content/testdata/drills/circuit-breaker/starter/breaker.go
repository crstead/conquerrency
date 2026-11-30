// Package breaker stops calling a failing dependency for a while.
package breaker

import (
	"errors"
	"time"
)

// ErrOpen is returned by Call, without running f, while the breaker is
// open or a trial call is in flight.
var ErrOpen = errors.New("breaker: circuit open")

// Breaker is a circuit breaker. It is safe for concurrent use.
type Breaker struct {
}

// New returns a closed Breaker that opens after threshold failures in a
// row and lets a trial call through once coolDown has passed.
func New(threshold int, coolDown time.Duration) *Breaker {
	return &Breaker{}
}

// Call runs f and returns its error, unless the breaker refuses, in which
// case it returns ErrOpen without running f.
func (b *Breaker) Call(f func() error) error {
	return nil
}
