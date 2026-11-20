package audit

import (
	"context"
	"slices"
	"sync"
	"testing"
	"testing/synctest"
)

func TestTeeCopiesEveryEvent(t *testing.T) {
	// synctest fails with "blocked goroutines remain" if anything the test
	// started is stuck when it ends.
	synctest.Test(t, func(t *testing.T) {
		in := make(chan Event)
		go func() {
			defer close(in)
			for i, a := range []string{"login", "export", "logout"} {
				in <- Event{i + 1, a}
			}
		}()
		store, monitor := Tee(context.Background(), in)

		var wg sync.WaitGroup
		var stored, monitored []Event
		wg.Go(func() {
			for e := range store {
				stored = append(stored, e)
			}
		})
		wg.Go(func() {
			for e := range monitor {
				monitored = append(monitored, e)
			}
		})
		wg.Wait()

		want := []Event{{1, "login"}, {2, "export"}, {3, "logout"}}
		if !slices.Equal(stored, want) || !slices.Equal(monitored, want) {
			t.Errorf("store got %v, monitor got %v, want %v each", stored, monitored, want)
		}
	})
}
