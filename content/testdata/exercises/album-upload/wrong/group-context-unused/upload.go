package album

import (
	"context"

	"golang.org/x/sync/errgroup"
)

type UploadFunc func(ctx context.Context, photo string) error

// The group has a context that the first error cancels, but the uploads
// are still given the caller's, so nothing tells them to stop.
func UploadAll(ctx context.Context, photos []string, upload UploadFunc) error {
	g, _ := errgroup.WithContext(ctx)
	g.SetLimit(4)
	for _, p := range photos {
		g.Go(func() error { return upload(ctx, p) })
	}
	return g.Wait()
}
