// Package recv receives with a deadline.
package recv

import (
	"errors"
	"time"
)

// ErrTimeout is returned by Recv when no value arrives in time.
var ErrTimeout = errors.New("recv: timed out")

// Recv receives one value from ch, waiting at most timeout. If none
// arrives in time it returns the zero value and ErrTimeout.
func Recv[T any](ch <-chan T, timeout time.Duration) (T, error) {
	select {
	case v := <-ch:
		return v, nil
	case <-time.After(timeout):
		var zero T
		return zero, ErrTimeout
	}
}
