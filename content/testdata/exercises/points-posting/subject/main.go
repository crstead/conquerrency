package main

import (
	"context"
	"fmt"
	"os/signal"
	"sync"
	"syscall"
	"time"
)

// post writes one store's day of loyalty points to the ledger. A write
// takes a while, and a write whose context is done is rolled back.
func post(ctx context.Context, store string) string {
	select {
	case <-time.After(200 * time.Millisecond):
		return store + ": posted"
	case <-ctx.Done():
		return store + ": rolled back (" + ctx.Err().Error() + ")"
	}
}

func main() {
	// On SIGTERM (a deploy) the poster drains: it waits for the stores
	// in progress before exiting.
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM)
	defer stop()

	stores := []string{"store-12", "store-31", "store-47"}
	results := make([]string, len(stores))
	started := make(chan struct{}, len(stores))
	var wg sync.WaitGroup
	for i, s := range stores {
		wg.Go(func() {
			started <- struct{}{}
			results[i] = post(ctx, s)
		})
	}
	for range stores {
		<-started
	}

	// The orchestrator starts a deploy while the posts are in progress.
	syscall.Kill(syscall.Getpid(), syscall.SIGTERM)

	<-ctx.Done()
	fmt.Println("SIGTERM: waiting for posts in progress")
	wg.Wait()
	for _, r := range results {
		fmt.Println(r)
	}
}
