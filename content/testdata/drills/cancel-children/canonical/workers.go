// Package workers runs a group of workers under one context.
package workers

import (
	"context"
	"sync"
)

// Start starts n workers, each in its own goroutine, calling worker(ctx, i)
// for i from 0 to n-1 with a context derived from parent. It returns at
// once. stop cancels the workers' context and returns once every worker
// has returned; it may be called more than once.
func Start(parent context.Context, n int, worker func(ctx context.Context, i int)) (stop func()) {
	ctx, cancel := context.WithCancel(parent)
	var wg sync.WaitGroup
	for i := range n {
		wg.Go(func() { worker(ctx, i) })
	}
	return func() {
		cancel()
		wg.Wait()
	}
}
