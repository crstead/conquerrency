package metering

import (
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

func TestBatchesArePosted(t *testing.T) {
	// synctest runs this on a fake clock, so it takes no real time.
	synctest.Test(t, func(t *testing.T) {
		var mu sync.Mutex
		var sizes []int
		m := NewMeter(100, 10*time.Second, func(b []Usage) {
			time.Sleep(300 * time.Millisecond) // the billing provider is slow
			mu.Lock()
			defer mu.Unlock()
			sizes = append(sizes, len(b))
		})
		for range 250 {
			m.Record(Usage{"acme", 1})
		}
		time.Sleep(time.Minute)
		mu.Lock()
		if len(sizes) != 3 || sizes[0] != 100 || sizes[1] != 100 || sizes[2] != 50 {
			t.Errorf("250 usages recorded, batches of 100, a minute later: posted batches of %v, want [100 100 50]", sizes)
		}
		mu.Unlock()
		m.Close()
	})
}
