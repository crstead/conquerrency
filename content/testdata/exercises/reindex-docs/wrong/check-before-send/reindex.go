package reindex

import (
	"context"
	"fmt"

	"golang.org/x/sync/errgroup"
)

type ListFunc func(ctx context.Context, page int) ([]string, error)

type IndexFunc func(ctx context.Context, id string) error

// Checking ctx before each send misses the case that matters: the lister
// is already blocked in a send when the workers stop, and nothing wakes it.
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
				if err := ctx.Err(); err != nil {
					return err
				}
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
