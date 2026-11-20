package reindex

import (
	"context"
	"fmt"

	"golang.org/x/sync/errgroup"
)

// A ListFunc returns one page of document IDs from the document store;
// an empty page means there are no more. It gives up and returns
// ctx.Err() once ctx is done.
type ListFunc func(ctx context.Context, page int) ([]string, error)

// An IndexFunc fetches one document and adds it to the search index. It
// gives up and returns ctx.Err() once ctx is done.
type IndexFunc func(ctx context.Context, id string) error

// Reindex rebuilds the search index: one goroutine pages through the
// store's document IDs while `workers` goroutines index them. The first
// error aborts the rebuild and is returned.
func Reindex(ctx context.Context, list ListFunc, index IndexFunc, workers int) error {
	g, ctx := errgroup.WithContext(ctx)
	ids := make(chan string)

	g.Go(func() error {
		defer close(ids)
		for page := 0; ; page++ {
			batch, err := list(ctx, page)
			if err != nil {
				return fmt.Errorf("listing page %d: %w", page, err)
			}
			if len(batch) == 0 {
				return nil
			}
			for _, id := range batch {
				// After an error the workers stop receiving, so a plain
				// send would wait forever, and so would g.Wait. Every
				// blocking step in the group must also end on ctx.Done().
				select {
				case ids <- id:
				case <-ctx.Done():
					return ctx.Err()
				}
			}
		}
	})

	for range workers {
		g.Go(func() error {
			for id := range ids {
				if err := index(ctx, id); err != nil {
					return fmt.Errorf("indexing %s: %w", id, err)
				}
			}
			return nil
		})
	}

	return g.Wait()
}
