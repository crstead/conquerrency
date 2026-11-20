package album

import (
	"context"

	"golang.org/x/sync/errgroup"
)

// An UploadFunc uploads one photo to storage. It gives up and returns
// ctx.Err() once ctx is done.
type UploadFunc func(ctx context.Context, photo string) error

// UploadAll uploads every photo of an album, up to 4 at a time. An album
// with a missing photo is no use, so if one upload fails, the rest are
// called off and UploadAll returns that upload's error.
func UploadAll(ctx context.Context, photos []string, upload UploadFunc) error {
	// The group's context is cancelled as soon as one function returns an
	// error. Each upload must be given that context, not the caller's,
	// or nothing tells it to stop.
	g, ctx := errgroup.WithContext(ctx)
	g.SetLimit(4)
	for _, p := range photos {
		g.Go(func() error { return upload(ctx, p) })
	}
	// Wait still waits for every upload to return, and returns the first
	// error: the failed upload's, not the context.Canceled of the others.
	return g.Wait()
}
