package main

import (
	"context"
	"errors"
	"slices"
	"testing"
	"testing/synctest"
	"time"
)

var want = []string{
	"SKU-100: 12.50 from primary",
	"SKU-200: 4.10 from backup",
	"SKU-300: 99.00 from primary",
	"SKU-400: 0.75 from backup",
}

// With a request's context, cancelled once the request is over, the
// stuck goroutines take their ctx.Done() case and finish: nothing is left
// when the bubble ends.
func TestRequestContextFreesThem(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		start := time.Now()
		if got := run(ctx); !slices.Equal(got, want) {
			t.Errorf("run() = %q, want %q", got, want)
		}
		// 5ms + 60ms (backup asked at 50ms) + 80ms + 15ms (backup asked at 5ms)
		if d := time.Since(start); d != 160*time.Millisecond {
			t.Errorf("run() took %v, want 160ms", d)
		}
		cancel()
		synctest.Wait()
	})
}

// priceFixed is Price with the fix: the send also gives up when hctx is
// done, which it is as soon as Price returns.
func priceFixed(pc *PriceClient, ctx context.Context, customer, sku string) (int, string, error) {
	hctx, cancel := context.WithCancel(ctx)
	defer cancel()
	out := make(chan quote)
	ask := func(r replica) {
		go func() {
			cents, err := r.price(hctx, customer, sku)
			select {
			case out <- quote{cents, r.name, err}:
			case <-hctx.Done():
			}
		}()
	}
	ask(pc.primary)
	hedge := time.NewTimer(pc.hedgeAfter)
	defer hedge.Stop()
	backupAsked := false
	var errs []error
	for {
		select {
		case q := <-out:
			if q.err == nil {
				return q.cents, q.from, nil
			}
			errs = append(errs, q.err)
			if len(errs) == 2 {
				return 0, "", errors.Join(errs...)
			}
			if !backupAsked {
				ask(pc.backup)
				backupAsked = true
			}
		case <-hedge.C:
			if !backupAsked {
				ask(pc.backup)
				backupAsked = true
			}
		case <-ctx.Done():
			return 0, "", ctx.Err()
		}
	}
}

func TestFixLeavesNothing(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		for _, sku := range []string{"SKU-100", "SKU-200", "SKU-300", "SKU-400"} {
			if _, _, err := priceFixed(client, context.Background(), "C-1042", sku); err != nil {
				t.Errorf("priceFixed(%s) = %v", sku, err)
			}
		}
		synctest.Wait()
	})
}

// Runs last. In the batch job the context is never cancelled: the primary
// for SKU-200 and the backup for SKU-300 lose, are cancelled through hctx,
// and then wait for ever to send, since their select watches ctx, not
// hctx. synctest fails with "blocked goroutines remain".
func TestBatchJobLeaks(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		if got := run(context.Background()); !slices.Equal(got, want) {
			t.Errorf("run() = %q, want %q", got, want)
		}
	})
}
