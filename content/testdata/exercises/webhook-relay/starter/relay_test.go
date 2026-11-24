package webhook

import (
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

func TestShutdownDeliversQueuedEvents(t *testing.T) {
	// synctest runs this on a fake clock, so it takes no real time.
	synctest.Test(t, func(t *testing.T) {
		var mu sync.Mutex
		var delivered []string
		r := NewRelay(2, 10, func(e Event) {
			time.Sleep(time.Second) // the customer's endpoint is slow
			mu.Lock()
			delivered = append(delivered, e.ID)
			mu.Unlock()
		})
		for _, id := range []string{"evt-1", "evt-2", "evt-3"} {
			if err := r.Submit(Event{ID: id, URL: "https://example.com/hook"}); err != nil {
				t.Fatalf("Submit(%s) = %v", id, err)
			}
		}
		r.Shutdown()

		mu.Lock()
		defer mu.Unlock()
		if len(delivered) != 3 {
			t.Errorf("when Shutdown returned, %d of 3 accepted events had been delivered", len(delivered))
		}
	})
}
