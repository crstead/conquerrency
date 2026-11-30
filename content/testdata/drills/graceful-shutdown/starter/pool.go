// Package drain is a worker pool that shuts down gracefully.
package drain

import (
	"context"
	"errors"
)

var ErrClosed = errors.New("drain: pool is shut down")

// Pool hands jobs to a fixed set of workers.
type Pool struct {
}

// Start starts workers goroutines (at least 1), each handling jobs one
// at a time with handle, under the pool's job context.
func Start(workers int, handle func(ctx context.Context, job string)) *Pool {
	return &Pool{}
}

// Submit hands job to an idle worker, blocking until one takes it. Once
// Shutdown has been called it returns ErrClosed; a Submit blocked at that
// moment returns at once.
func (p *Pool) Submit(job string) error {
	return nil
}

// Shutdown stops intake and waits for the jobs in progress to finish. If
// ctx is done first, it cancels the jobs' context, waits for the workers
// to return and returns ctx.Err(). Call it once.
func (p *Pool) Shutdown(ctx context.Context) error {
	return nil
}
