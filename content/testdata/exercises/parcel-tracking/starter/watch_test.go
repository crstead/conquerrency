package tracking

import (
	"context"
	"fmt"
	"testing"
	"testing/synctest"
	"time"
)

func TestWatchAfterPageCloses(t *testing.T) {
	// synctest uses a fake clock, and fails with "blocked goroutines
	// remain" if anything the test started is stuck when it ends.
	synctest.Test(t, func(t *testing.T) {
		polls := 0
		status := func() string {
			polls++
			return fmt.Sprintf("scan %d", polls) // a new scan every poll
		}
		ctx, cancel := context.WithCancel(context.Background())
		updates := Watch(ctx, status, time.Second)
		if got := <-updates; got != "scan 1" {
			t.Fatalf("first update = %q, want %q", got, "scan 1")
		}
		time.Sleep(1500 * time.Millisecond)
		cancel() // the customer closes the page; nothing reads updates any more
		time.Sleep(time.Minute)
		synctest.Wait()
	})
}
