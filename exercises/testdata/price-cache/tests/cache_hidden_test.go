package prices

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// slowService counts calls per sku and takes a while to answer.
type slowService struct {
	mu    sync.Mutex
	calls map[string]int
}

func (s *slowService) fetch(sku string) int {
	s.mu.Lock()
	s.calls[sku]++
	s.mu.Unlock()
	time.Sleep(20 * time.Millisecond)
	return len(sku) * 100
}

func TestManyCallersManySKUs(t *testing.T) {
	s := &slowService{calls: map[string]int{}}
	c := New(s.fetch)
	skus := []string{"lamp", "desk", "chair"}
	var wg sync.WaitGroup
	for range 4 {
		for _, sku := range skus {
			wg.Go(func() {
				if p, want := c.Price(sku), len(sku)*100; p != want {
					t.Errorf("Price(%s) = %d, want %d", sku, p, want)
				}
			})
		}
	}
	wg.Wait()
	for _, sku := range skus {
		if n := s.calls[sku]; n != 1 {
			t.Errorf("pricing service called %d times for %s, want 1", n, sku)
		}
	}
}

func TestCachedPriceDoesNotFetch(t *testing.T) {
	var calls atomic.Int32
	c := New(func(sku string) int {
		calls.Add(1)
		return 5
	})
	c.Price("pen")
	c.Price("pen")
	c.Price("pen")
	if n := calls.Load(); n != 1 {
		t.Errorf("pricing service called %d times for a cached sku, want 1", n)
	}
}

func TestZeroPriceIsCached(t *testing.T) {
	var calls atomic.Int32
	c := New(func(sku string) int {
		calls.Add(1)
		return 0 // a free sample
	})
	var wg sync.WaitGroup
	for range 3 {
		wg.Go(func() { c.Price("sample") })
	}
	wg.Wait()
	c.Price("sample")
	if n := calls.Load(); n != 1 {
		t.Errorf("pricing service called %d times for a free sku, want 1", n)
	}
}
