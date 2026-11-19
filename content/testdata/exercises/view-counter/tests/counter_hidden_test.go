package views

import (
	"sync"
	"testing"
)

func TestValueWhileIncrementing(t *testing.T) {
	var c Counter
	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			for range 1000 {
				c.Inc()
			}
		})
	}
	// A dashboard reads the count while views are still coming in.
	wg.Go(func() {
		last := int64(0)
		for range 1000 {
			v := c.Value()
			if v < last {
				t.Errorf("Value() went backwards: %d after %d", v, last)
				return
			}
			last = v
		}
	})
	wg.Wait()
	if got := c.Value(); got != 4000 {
		t.Errorf("Value() = %d after 4000 views, want 4000", got)
	}
}

func TestZeroValueIsReady(t *testing.T) {
	var c Counter
	if got := c.Value(); got != 0 {
		t.Errorf("new Counter: Value() = %d, want 0", got)
	}
	c.Inc()
	if got := c.Value(); got != 1 {
		t.Errorf("after one Inc: Value() = %d, want 1", got)
	}
}
