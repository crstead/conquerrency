package archive

import (
	"context"
	"fmt"
	"sync"
)

type Copier func(ctx context.Context, folder string) error

// The feeder can no longer get stuck, but each copy still runs under the
// caller's ctx, so a failure doesn't cancel the copies in flight: Archive
// waits for them to finish on their own.
func Archive(ctx context.Context, folders []string, workers int, copyFolder Copier) error {
	jobCtx, fail := context.WithCancelCause(ctx)
	defer fail(nil)

	todo := make(chan string)
	go func() {
		defer close(todo)
		for _, t := range folders {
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
				if err := copyFolder(ctx, t); err != nil {
					fail(fmt.Errorf("copying %s: %w", t, err))
					return
				}
			}
		})
	}
	wg.Wait()
	return context.Cause(jobCtx)
}
