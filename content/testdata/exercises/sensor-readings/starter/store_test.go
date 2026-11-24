package telemetry

import (
	"slices"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

func TestFullBatches(t *testing.T) {
	// synctest runs this on a fake clock, so it takes no real time.
	synctest.Test(t, func(t *testing.T) {
		sensor := make(chan Reading)
		go func() {
			for range 30 {
				sensor <- Reading{"freezer-3", -18.5}
				time.Sleep(time.Second)
			}
			time.Sleep(time.Hour)
			close(sensor) // the end of the shift
		}()
		var mu sync.Mutex
		var sizes []int
		done := make(chan struct{})
		go func() {
			defer close(done)
			Run([]<-chan Reading{sensor}, 10, time.Minute, func(b []Reading) {
				mu.Lock()
				defer mu.Unlock()
				sizes = append(sizes, len(b))
			})
		}()
		<-done
		if want := []int{10, 10, 10}; !slices.Equal(sizes, want) {
			t.Errorf("30 readings a second apart, batches of 10: wrote batches of %v, want %v", sizes, want)
		}
	})
}
