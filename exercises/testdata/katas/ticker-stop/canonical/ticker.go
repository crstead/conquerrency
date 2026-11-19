// Package ticker runs a function at a fixed interval.
package ticker

import "time"

// Every calls tick every d, from one goroutine of its own, starting d
// from now, and returns at once. stop ends the loop and returns once it
// has exited: no tick runs after stop returns. Call stop exactly once.
func Every(d time.Duration, tick func()) (stop func()) {
	done := make(chan struct{})
	exited := make(chan struct{})
	go func() {
		defer close(exited)
		ticker := time.NewTicker(d)
		defer ticker.Stop()
		for {
			select {
			case <-done:
				return
			case <-ticker.C:
				tick()
			}
		}
	}()
	return func() {
		close(done)
		<-exited
	}
}
