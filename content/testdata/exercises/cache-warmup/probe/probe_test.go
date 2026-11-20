package main

import (
	"context"
	"testing"
	"testing/synctest"
	"time"

	"golang.org/x/sync/errgroup"
)

// The first error wins, and Wait waits for the slowest warmer: images,
// which never looks at ctx. Products stops after the page in progress.
func TestRun(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		pagesLoaded = 0
		took, err := run()
		if err == nil || err.Error() != "users: connection refused" {
			t.Errorf("run() error = %v, want users: connection refused", err)
		}
		if took != 1500*time.Millisecond {
			t.Errorf("run() took %v, want 1.5s", took)
		}
		if pagesLoaded != 1 {
			t.Errorf("products loaded %d pages, want 1", pagesLoaded)
		}
	})
}

// With waits that also select on ctx.Done(), everything stops when users
// fails, 50ms in.
func TestCtxAwareWaitsStopAtTheFailure(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		sleep := func(ctx context.Context, d time.Duration) error {
			select {
			case <-time.After(d):
				return nil
			case <-ctx.Done():
				return ctx.Err()
			}
		}
		start := time.Now()
		g, ctx := errgroup.WithContext(context.Background())
		g.Go(func() error { return warmUsers(ctx) })
		g.Go(func() error {
			for range 20 {
				if err := sleep(ctx, 100*time.Millisecond); err != nil {
					return err
				}
			}
			return nil
		})
		g.Go(func() error { return sleep(ctx, 1500*time.Millisecond) })
		err := g.Wait()
		if took := time.Since(start); took != 50*time.Millisecond || err == nil || err.Error() != "users: connection refused" {
			t.Errorf("ctx-aware warm = %v after %v, want users: connection refused after 50ms", err, took)
		}
	})
}
