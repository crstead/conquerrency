package main

import (
	"context"
	"errors"
	"fmt"
	"time"

	"golang.org/x/sync/errgroup"
)

// pagesLoaded counts the product pages warmProducts has loaded.
var pagesLoaded int

// warmUsers loads the user cache. The user database is down today.
func warmUsers(ctx context.Context) error {
	time.Sleep(50 * time.Millisecond)
	return errors.New("users: connection refused")
}

// warmProducts loads the product cache, 20 pages of 100ms each. Before each
// page it checks whether startup has been called off.
func warmProducts(ctx context.Context) error {
	for range 20 {
		if err := ctx.Err(); err != nil {
			return err
		}
		time.Sleep(100 * time.Millisecond)
		pagesLoaded++
	}
	return nil
}

// warmImages loads the image cache from a storage bucket.
func warmImages(ctx context.Context) error {
	time.Sleep(1500 * time.Millisecond)
	return errors.New("images: bucket not found")
}

// warm fills every cache at the same time. The first failure calls off
// startup.
func warm(ctx context.Context) error {
	g, ctx := errgroup.WithContext(ctx)
	g.Go(func() error { return warmUsers(ctx) })
	g.Go(func() error { return warmProducts(ctx) })
	g.Go(func() error { return warmImages(ctx) })
	return g.Wait()
}

func run() (time.Duration, error) {
	start := time.Now()
	err := warm(context.Background())
	return time.Since(start), err
}

func main() {
	took, err := run()
	if err != nil {
		fmt.Printf("startup failed after %v: %v\n", took.Truncate(100*time.Millisecond), err)
		return
	}
	fmt.Println("caches warm")
}
