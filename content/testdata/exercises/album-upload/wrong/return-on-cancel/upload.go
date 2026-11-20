package album

import (
	"context"

	"golang.org/x/sync/errgroup"
)

type UploadFunc func(ctx context.Context, photo string) error

// Returns the error as soon as the group is cancelled, without waiting for
// the called-off uploads to return: they are still running afterwards.
func UploadAll(ctx context.Context, photos []string, upload UploadFunc) error {
	g, gctx := errgroup.WithContext(ctx)
	g.SetLimit(4)
	done := make(chan error, 1)
	go func() {
		for _, p := range photos {
			g.Go(func() error { return upload(gctx, p) })
		}
		done <- g.Wait()
	}()
	select {
	case err := <-done:
		return err
	case <-gctx.Done():
		return context.Cause(gctx)
	}
}
