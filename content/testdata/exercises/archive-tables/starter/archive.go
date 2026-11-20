package archive

import (
	"context"
	"fmt"
	"sync"
)

// A Copier copies one database table to cold storage. It honours its
// context: once ctx is done it stops and returns an error.
type Copier func(ctx context.Context, table string) error

// Archive copies every table with workers copies running at a time. At the
// first failed copy it stops: the copies still running are cancelled, no new
// copy starts, and once they have all returned it returns that failure. If
// ctx is done first, it stops the same way and returns context.Cause(ctx).
// When it returns, nothing it started is still running.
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
