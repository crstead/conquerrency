package timeout

import (
	"errors"
	"testing"
	"testing/synctest"
	"time"
)

func TestCallTimesOut(t *testing.T) {
	// synctest uses a fake clock, and fails with "blocked goroutines
	// remain" if anything the test started is stuck when it ends.
	synctest.Test(t, func(t *testing.T) {
		finished := make(chan struct{})
		slow := func() int {
			defer close(finished)
			time.Sleep(2 * time.Second)
			return 42
		}
		if _, err := Call(slow, time.Second); !errors.Is(err, ErrTimeout) {
			t.Fatalf("err = %v, want ErrTimeout", err)
		}
		<-finished      // let slow finish
		synctest.Wait() // and whatever Call started settle
	})
}
