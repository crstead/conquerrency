// Package each runs a function over items with bounded parallelism.
package each

import (
	"context"

	"golang.org/x/sync/errgroup"
)

// ForEach calls f(ctx, item) for every item, each in its own goroutine,
// with at most limit running at once, and returns the first error. The
// first error cancels the context passed to the other calls.
func ForEach[T any](ctx context.Context, items []T, limit int, f func(ctx context.Context, item T) error) error {
	g, ctx := errgroup.WithContext(ctx)
	g.SetLimit(limit)
	for _, item := range items {
		g.Go(func() error { return f(ctx, item) })
	}
	return g.Wait()
}
