package archive

import (
	"context"
	"fmt"
	"sync"
)

// A Copier copies one closed case's folder to cold storage. It honours its
// context: once ctx is done it stops and returns an error.
type Copier func(ctx context.Context, folder string) error

// Archive copies every folder with workers copies running at a time. At the
// first failed copy it stops: the copies still running are cancelled, no new
// copy starts, and once they have all returned it returns that failure. If
// ctx is done first, it stops the same way and returns context.Cause(ctx).
// When it returns, nothing it started is still running.
func Archive(ctx context.Context, folders []string, workers int, copyFolder Copier) error {
	// jobCtx is done when the caller's ctx is, or at the first failure.
	jobCtx, fail := context.WithCancelCause(ctx)
	defer fail(nil)

	todo := make(chan string)
	go func() {
		defer close(todo)
		for _, t := range folders {
			// Once the workers stop, nobody receives: the send must also
			// watch jobCtx, or the feeder blocks here forever.
			select {
			case todo <- t:
			case <-jobCtx.Done():
				return
			}
		}
	}()

	var wg sync.WaitGroup
	for range workers {
		wg.Go(func() {
			for t := range todo {
				if jobCtx.Err() != nil {
					return
				}
				// jobCtx, not ctx: a failure elsewhere must reach the
				// copies in flight, not only the caller's cancel.
				if err := copyFolder(jobCtx, t); err != nil {
					fail(fmt.Errorf("copying %s: %w", t, err))
					return
				}
			}
		})
	}
	wg.Wait()
	return context.Cause(jobCtx)
}
