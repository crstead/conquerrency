package archive

import (
	"context"
	"fmt"
	"sync"
)

type Copier func(ctx context.Context, folder string) error

// A failure now cancels the copies in flight, but once the workers have
// stopped, the feeder blocks forever on its next send.
func Archive(ctx context.Context, folders []string, workers int, copyFolder Copier) error {
	jobCtx, fail := context.WithCancelCause(ctx)
	defer fail(nil)

	todo := make(chan string)
	go func() {
		defer close(todo)
		for _, t := range folders {
			todo <- t
		}
	}()

	var wg sync.WaitGroup
	for range workers {
		wg.Go(func() {
			for t := range todo {
				if jobCtx.Err() != nil {
					return
				}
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
