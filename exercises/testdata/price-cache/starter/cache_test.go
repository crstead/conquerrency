package prices

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestPriceFetchesOncePerSKU(t *testing.T) {
	var calls atomic.Int32
	c := New(func(sku string) int {
		calls.Add(1)
		time.Sleep(20 * time.Millisecond) // the pricing service is slow
		return 999
	})
	var wg sync.WaitGroup
	for range 5 {
		wg.Go(func() {
			if p := c.Price("lamp"); p != 999 {
				t.Errorf("Price(lamp) = %d, want 999", p)
			}
		})
	}
	wg.Wait()
	if n := calls.Load(); n != 1 {
		t.Errorf("pricing service called %d times for one sku, want 1", n)
	}
}
