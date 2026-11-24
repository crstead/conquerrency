package shipping

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

func TestTwoTabsShareOneCarrierCall(t *testing.T) {
	// synctest runs this on a fake clock, so the slow carrier takes no
	// real time.
	synctest.Test(t, func(t *testing.T) {
		var calls atomic.Int32
		q := NewQuoter(func(ctx context.Context, cart string) (Quote, error) {
			calls.Add(1)
			select {
			case <-time.After(2 * time.Second):
				return Quote{Cents: 495, Days: 2}, nil
			case <-ctx.Done():
				return Quote{}, ctx.Err()
			}
		})
		var wg sync.WaitGroup
		for range 2 {
			wg.Go(func() {
				got, err := q.Quote(context.Background(), "cart-31")
				if want := (Quote{495, 2}); got != want || err != nil {
					t.Errorf("Quote = %v, %v; want %v, nil", got, err, want)
				}
			})
		}
		wg.Wait()
		if n := calls.Load(); n != 1 {
			t.Errorf("two tabs quoting the same cart called the carrier %d times, want once", n)
		}
	})
}
