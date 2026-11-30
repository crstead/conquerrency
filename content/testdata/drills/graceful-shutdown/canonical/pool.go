// Package drain is a worker pool that shuts down gracefully.
package drain

import (
	"context"
	"errors"
	"sync"
)

var ErrClosed = errors.New("drain: pool is shut down")

// Pool hands jobs to a fixed set of workers.
type Pool struct {
	jobs    chan string   // unbuffered, never closed
	quit    chan struct{} // closed by Shutdown: stop intake
	ctx     context.Context
	cancel  context.CancelFunc
	workers sync.WaitGroup
}

// Start starts workers goroutines (at least 1), each handling jobs one
// at a time with handle, under the pool's job context.
func Start(workers int, handle func(ctx context.Context, job string)) *Pool {
	ctx, cancel := context.WithCancel(context.Background())
	p := &Pool{jobs: make(chan string), quit: make(chan struct{}), ctx: ctx, cancel: cancel}
	for range max(workers, 1) {
		p.workers.Go(func() {
			for {
				select {
				case job := <-p.jobs:
					handle(p.ctx, job)
				case <-p.quit:
					return
				}
			}
		})
	}
	return p
}

// Submit hands job to an idle worker, blocking until one takes it. Once
// Shutdown has been called it returns ErrClosed; a Submit blocked at that
// moment returns at once.
func (p *Pool) Submit(job string) error {
	// Check quit first: if it's closed, don't hand out anything new, even
	// if a worker happens to be free.
	select {
	case <-p.quit:
		return ErrClosed
	default:
	}
	select {
	case p.jobs <- job:
		return nil
	case <-p.quit:
		return ErrClosed
	}
}

// Shutdown stops intake and waits for the jobs in progress to finish. If
// ctx is done first, it cancels the jobs' context, waits for the workers
// to return and returns ctx.Err(). Call it once.
func (p *Pool) Shutdown(ctx context.Context) error {
	close(p.quit) // stop intake; jobs is never closed, so no send can panic
	done := make(chan struct{})
	go func() {
		p.workers.Wait()
		close(done)
	}()
	select {
	case <-done:
		p.cancel()
		return nil
	case <-ctx.Done():
		p.cancel() // the deadline: stragglers must stop
		<-done     // and have stopped before we return
		return ctx.Err()
	}
}
