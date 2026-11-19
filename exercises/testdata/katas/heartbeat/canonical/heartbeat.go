// Package heartbeat runs a worker that shows it's alive.
package heartbeat

import (
	"context"
	"time"
)

// Work starts a worker that sends do(job) on results for each job from
// in, and a heartbeat on beats every interval while it isn't inside do.
// Heartbeats nobody has taken are dropped. Both channels are closed when
// the worker exits: once in is closed and drained, or ctx is done.
func Work(ctx context.Context, interval time.Duration, in <-chan int, do func(int) int) (<-chan struct{}, <-chan int) {
	beats := make(chan struct{}, 1)
	results := make(chan int)
	go func() {
		defer close(beats)
		defer close(results)
		ticker := time.NewTicker(interval)
		defer ticker.Stop()

		beat := func() {
			select {
			case beats <- struct{}{}:
			default: // nobody's listening: drop it
			}
		}

		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				beat()
			case job, ok := <-in:
				if !ok {
					return
				}
				r := do(job)
			send:
				for {
					select {
					case <-ctx.Done():
						return
					case <-ticker.C:
						beat()
					case results <- r:
						break send
					}
				}
			}
		}
	}()
	return beats, results
}
