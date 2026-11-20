package archive

import (
	"context"
	"fmt"
	"sync"
)

type Copier func(ctx context.Context, table string) error

// A failure now cancels the copies in flight, but once the workers have
// stopped, the feeder blocks forever on its next send.
func Archive(ctx context.Context, tables []string, workers int, copyTable Copier) error {
	jobCtx, fail := context.WithCancelCause(ctx)
	defer fail(nil)

	todo := make(chan string)
	go func() {
		defer close(todo)
		for _, t := range tables {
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
				if err := copyTable(jobCtx, t); err != nil {
					fail(fmt.Errorf("copying %s: %w", t, err))
					return
				}
			}
		})
	}
	wg.Wait()
	return context.Cause(jobCtx)
}
