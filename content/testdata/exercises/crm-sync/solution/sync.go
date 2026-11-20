package crm

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"
)

// A Contact is one customer record to copy into the CRM.
type Contact struct {
	ID    int
	Email string
}

// A Pusher sends one contact to the CRM. It honours its context: once ctx
// is done it gives up and returns ctx.Err().
type Pusher func(ctx context.Context, c Contact) error

const (
	pushTimeout = 5 * time.Second // the most one push may take
	backoff     = time.Second     // the wait before trying a failed push again
	tries       = 3               // pushes per contact before giving up on it
)

// SyncAll pushes every page of contacts to the CRM, one page after another;
// the contacts on a page are pushed at the same time. It returns nil once
// every contact is in, or an error naming the contacts that failed. Once ctx
// is done it stops straight away and returns an error that is ctx.Err().
func SyncAll(ctx context.Context, pages [][]Contact, push Pusher) error {
	for _, page := range pages {
		if err := syncPage(ctx, page, push); err != nil {
			return err
		}
	}
	return nil
}

// syncPage pushes every contact on a page at the same time.
func syncPage(ctx context.Context, page []Contact, push Pusher) error {
	errs := make([]error, len(page))
	var wg sync.WaitGroup
	for i, c := range page {
		wg.Go(func() { errs[i] = pushWithRetry(ctx, c, push) })
	}
	wg.Wait()
	return errors.Join(errs...)
}

// pushWithRetry pushes one contact, giving each push at most pushTimeout,
// and tries again after backoff if it fails, up to tries pushes in all.
func pushWithRetry(ctx context.Context, c Contact, push Pusher) error {
	var err error
	for try := 1; try <= tries; try++ {
		if try > 1 {
			// The wait between tries is a blocking step too.
			select {
			case <-time.After(backoff):
			case <-ctx.Done():
				return ctx.Err()
			}
		}
		// Derived from ctx, not from Background: the per-push limit is
		// added to the caller's cancellation, not swapped for it.
		pctx, cancel := context.WithTimeout(ctx, pushTimeout)
		err = push(pctx, c)
		cancel()
		if err == nil {
			return nil
		}
		if ctx.Err() != nil {
			// The push failed because the whole sync was cancelled, not
			// because of this contact: don't try again.
			return ctx.Err()
		}
	}
	return fmt.Errorf("contact %d: %w", c.ID, err)
}
