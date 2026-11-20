package deploy

import (
	"errors"
	"time"
)

// ErrNotReady is returned when a service doesn't become healthy in time.
var ErrNotReady = errors.New("service not ready")

// WaitReady polls a freshly deployed service until it's healthy. It calls
// healthy once straight away and then every interval, and returns nil as
// soon as a call reports true. If timeout passes (counted from when
// WaitReady was called) without that, it gives up with ErrNotReady.
func WaitReady(healthy func() bool, interval, timeout time.Duration) error {
	if healthy() {
		return nil
	}
	tick := time.NewTicker(interval)
	defer tick.Stop()
	for {
		select {
		case <-tick.C:
			if healthy() {
				return nil
			}
		case <-time.After(timeout):
			return ErrNotReady
		}
	}
}
