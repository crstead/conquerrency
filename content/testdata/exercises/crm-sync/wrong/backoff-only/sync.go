package crm

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"
)

type Contact struct {
	ID    int
	Email string
}

type Pusher func(ctx context.Context, c Contact) error

const (
	pushTimeout = 5 * time.Second
	backoff     = time.Second
	tries       = 3
)

func SyncAll(ctx context.Context, pages [][]Contact, push Pusher) error {
	for _, page := range pages {
		if err := syncPage(ctx, page, push); err != nil {
			return err
		}
	}
	return nil
}

func syncPage(ctx context.Context, page []Contact, push Pusher) error {
	errs := make([]error, len(page))
	var wg sync.WaitGroup
	for i, c := range page {
		wg.Go(func() { errs[i] = pushWithRetry(ctx, c, push) })
	}
	wg.Wait()
	return errors.Join(errs...)
}

// The backoff watches ctx, but each push still gets a context made from
// Background, so a push in flight never hears the cancel.
func pushWithRetry(ctx context.Context, c Contact, push Pusher) error {
	var err error
	for try := 1; try <= tries; try++ {
		if try > 1 {
			select {
			case <-time.After(backoff):
			case <-ctx.Done():
				return ctx.Err()
			}
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		pctx, cancel := context.WithTimeout(context.Background(), pushTimeout)
		err = push(pctx, c)
		cancel()
		if err == nil {
			return nil
		}
	}
	return fmt.Errorf("contact %d: %w", c.ID, err)
}
