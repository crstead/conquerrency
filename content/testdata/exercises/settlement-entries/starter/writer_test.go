package ledger

import (
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

func TestFlush(t *testing.T) {
	// synctest runs this on a fake clock, so it takes no real time.
	synctest.Test(t, func(t *testing.T) {
		var mu sync.Mutex
		written := 0
		w := NewWriter(100, time.Minute, func(b []Entry) {
			time.Sleep(50 * time.Millisecond) // the database is slow
			mu.Lock()
			defer mu.Unlock()
			written += len(b)
		})
		defer w.Close()
		for i := range 5 {
			w.Add(Entry{"merchant-17", int64(1000 + i)})
		}
		time.Sleep(time.Second)
		w.Flush()
		mu.Lock()
		defer mu.Unlock()
		if written != 5 {
			t.Errorf("5 entries added, then Flush: %d written when Flush returned, want 5", written)
		}
	})
}
