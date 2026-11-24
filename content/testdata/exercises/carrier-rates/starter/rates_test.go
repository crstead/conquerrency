package rates

import (
	"errors"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

// A carrier that was down comes back: once the cool-down has passed, the
// first checkout's request is the trial, and the checkouts that come in
// while it's in flight leave the carrier out.
func TestOneTrialAfterCoolDown(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var (
			mu    sync.Mutex
			calls int
			down  = true
			slow  = make(chan struct{})
		)
		parcelco := Carrier{Name: "parcelco", Quote: func(Parcel) (int, error) {
			mu.Lock()
			calls++
			d := down
			mu.Unlock()
			if d {
				return 0, errors.New("503 service unavailable")
			}
			<-slow // the trial takes a while
			return 650, nil
		}}
		swift := Carrier{Name: "swiftship", Quote: func(Parcel) (int, error) { return 900, nil }}
		s := NewShopper(parcelco, swift)
		p := Parcel{Grams: 1200, Postcode: "EH1 1AA"}

		for range 3 {
			s.Cheapest(p)
		}
		time.Sleep(30 * time.Second)
		mu.Lock()
		down, calls = false, 0
		mu.Unlock()

		var wg sync.WaitGroup
		for range 10 {
			wg.Go(func() { s.Cheapest(p) })
		}
		synctest.Wait()
		mu.Lock()
		n := calls
		mu.Unlock()
		if n != 1 {
			t.Errorf("parcelco was asked %d times while its trial was in flight, want 1", n)
		}
		close(slow)
		wg.Wait()
	})
}
