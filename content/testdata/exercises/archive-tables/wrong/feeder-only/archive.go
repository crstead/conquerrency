package archive

import (
	"context"
	"fmt"
	"sync"
)

type Copier func(ctx context.Context, table string) error

// The feeder can no longer get stuck, but each copy still runs under the
// caller's ctx, so a failure doesn't cancel the copies in flight: Archive
// waits for them to finish on their own.
func Archive(ctx context.Context, tables []string, workers int, copyTable Copier) error {
	jobCtx, fail := context.WithCancelCause(ctx)
	defer fail(nil)

	todo := make(chan string)
	go func() {
		defer close(todo)
		for _, t := range tables {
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
				if err := copyTable(ctx, t); err != nil {
					fail(fmt.Errorf("copying %s: %w", t, err))
					return
				}
			}
		})
	}
	wg.Wait()
	return context.Cause(jobCtx)
}
