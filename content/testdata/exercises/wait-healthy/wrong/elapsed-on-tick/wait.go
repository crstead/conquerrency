package deploy

import (
	"errors"
	"time"
)

// ErrNotReady is returned when a service doesn't become healthy in time.
var ErrNotReady = errors.New("service not ready")

// Gives up eventually, but only notices the deadline on a tick, so it
// returns up to an interval late (and makes one check too many).
func WaitReady(healthy func() bool, interval, timeout time.Duration) error {
	start := time.Now()
	if healthy() {
		return nil
	}
	tick := time.NewTicker(interval)
	defer tick.Stop()
	for range tick.C {
		if time.Since(start) >= timeout {
			return ErrNotReady
		}
		if healthy() {
			return nil
		}
	}
	return ErrNotReady
}
