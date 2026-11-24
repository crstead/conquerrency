package loyalty

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

func TestAwardsAfterABlip(t *testing.T) {
	// synctest runs this on a fake clock, so it takes no real time.
	synctest.Test(t, func(t *testing.T) {
		var mu sync.Mutex
		failed := map[string]bool{}
		call := func(ctx context.Context, a Award) error {
			time.Sleep(100 * time.Millisecond)
			mu.Lock()
			defer mu.Unlock()
			if !failed[a.Customer] { // a one-second blip: every first call fails
				failed[a.Customer] = true
				return errors.New("503 service unavailable")
			}
			return nil
		}
		c := NewClient(call)
		start := time.Now()
		var wg sync.WaitGroup
		for i := range 10 {
			wg.Go(func() { c.Award(context.Background(), Award{Customer: fmt.Sprintf("cust-%d", i), Points: 50}) })
		}
		wg.Wait()
		if d := time.Since(start); d > 2*time.Second {
			t.Errorf("10 awards, each failing once: the last finished after %v, want 1.2s", d)
		}
	})
}
