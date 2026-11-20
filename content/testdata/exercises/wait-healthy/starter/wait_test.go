package deploy

import (
	"testing"
	"testing/synctest"
	"time"
)

func TestWaitReadyComesUp(t *testing.T) {
	// synctest runs this on a fake clock, so it takes no real time.
	synctest.Test(t, func(t *testing.T) {
		calls := 0
		start := time.Now()
		err := WaitReady(func() bool {
			calls++
			return calls == 3 // healthy on the third check
		}, time.Second, 10*time.Second)
		if err != nil {
			t.Fatalf("WaitReady = %v, want nil", err)
		}
		if d := time.Since(start); d != 2*time.Second {
			t.Errorf("returned after %v, want 2s", d)
		}
	})
}
