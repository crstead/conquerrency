package reindex

import (
	"context"
	"fmt"

	"golang.org/x/sync/errgroup"
)

type ListFunc func(ctx context.Context, page int) ([]string, error)

type IndexFunc func(ctx context.Context, id string) error

// A buffer lets the lister run ahead, but once it's full after the workers
// have stopped, the next send blocks forever, as before.
func Reindex(ctx context.Context, list ListFunc, index IndexFunc, workers int) error {
	g, ctx := errgroup.WithContext(ctx)
	ids := make(chan string, 64)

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
				ids <- id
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
