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
func Work(ctx context.Context, interval time.Duration, in <-chan int, do func(int) int) (beats <-chan struct{}, results <-chan int) {
	return nil, nil
}
