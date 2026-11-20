package deploy

import (
	"errors"
	"time"
)

// ErrNotReady is returned when a service doesn't become healthy in time.
var ErrNotReady = errors.New("service not ready")

// Counts the deadline from the start, but sleeps a whole interval before
// looking at it, so it gives up late when timeout isn't a multiple of
// interval.
func WaitReady(healthy func() bool, interval, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	for {
		if healthy() {
			return nil
		}
		time.Sleep(interval)
		if !time.Now().Before(deadline) {
			return ErrNotReady
		}
	}
}
