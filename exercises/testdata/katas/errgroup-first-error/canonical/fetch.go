// Package fetch fetches many URLs at once.
package fetch

import (
	"context"

	"golang.org/x/sync/errgroup"
)

// FetchAll calls fetch for every URL, each in its own goroutine, and
// returns the bodies in input order. The first error cancels the context
// passed to the other calls, and is returned once they've all returned.
func FetchAll(ctx context.Context, urls []string, fetch func(ctx context.Context, url string) (string, error)) ([]string, error) {
	g, ctx := errgroup.WithContext(ctx)
	bodies := make([]string, len(urls))
	for i, url := range urls {
		g.Go(func() error {
			body, err := fetch(ctx, url)
			bodies[i] = body
			return err
		})
	}
	if err := g.Wait(); err != nil {
		return nil, err
	}
	return bodies, nil
}
