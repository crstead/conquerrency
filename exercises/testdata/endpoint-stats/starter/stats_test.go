package stats

import (
	"sync"
	"testing"
	"time"
)

func TestRecordFromManyGoroutines(t *testing.T) {
	r := New()
	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			for range 500 {
				r.Record("/search", 2*time.Millisecond)
			}
		})
	}
	wg.Wait()
	want := Stats{Count: 2000, Total: 4 * time.Second, Slowest: 2 * time.Millisecond}
	if got := r.Snapshot()["/search"]; got != want {
		t.Errorf("stats for /search = %+v, want %+v", got, want)
	}
}
