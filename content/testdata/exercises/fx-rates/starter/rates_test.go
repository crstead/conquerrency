package fx

import (
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

func TestQuotesShareOneFetch(t *testing.T) {
	// synctest runs this on a fake clock, so the slow provider takes no
	// real time.
	synctest.Test(t, func(t *testing.T) {
		var fetches atomic.Int32
		r := NewRates(func(pair string) (float64, error) {
			fetches.Add(1)
			time.Sleep(200 * time.Millisecond)
			return 1.08, nil
		})
		var wg sync.WaitGroup
		for range 50 {
			wg.Go(func() {
				if rate, err := r.Rate("EUR/USD"); rate != 1.08 || err != nil {
					t.Errorf("Rate = %v, %v; want 1.08, nil", rate, err)
				}
			})
		}
		wg.Wait()
		if n := fetches.Load(); n != 1 {
			t.Errorf("50 concurrent quotes called the provider %d times, want once", n)
		}
	})
}
