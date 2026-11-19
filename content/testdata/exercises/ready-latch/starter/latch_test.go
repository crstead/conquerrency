package latch

import (
	"sync"
	"testing"
	"testing/synctest"
)

func TestOpenReleasesWaiters(t *testing.T) {
	// synctest reports a deadlock immediately instead of hanging.
	synctest.Test(t, func(t *testing.T) {
		l := New()
		var wg sync.WaitGroup
		for range 3 {
			wg.Go(l.Wait)
		}
		l.Open()
		wg.Wait()
	})
}
