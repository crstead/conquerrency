package fxboard

import (
	"testing"
	"testing/synctest"
	"time"
)

// One branch's display has frozen and stopped reading. The other branches'
// displays must keep getting rates.
func TestFrozenDisplay(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		b := New()
		feed := make(chan Rate)
		done := make(chan struct{})
		go func() {
			defer close(done)
			b.Run(feed)
		}()
		frozen, unsubFrozen := b.Subscribe("EUR/GBP") // never reads
		live, unsubLive := b.Subscribe("EUR/GBP")

	rates:
		for seq := 1; seq <= 5; seq++ {
			select {
			case feed <- Rate{Pair: "EUR/GBP", Price: 0.85 + float64(seq)/1000, Seq: seq}:
			case <-time.After(time.Minute):
				t.Errorf("the feed wasn't read for a minute (rate %d)", seq)
				go func() {
					for range frozen { // unfreeze, so the test can end
					}
				}()
				break rates
			}
			synctest.Wait()
			select {
			case r := <-live:
				if r.Seq != seq {
					t.Errorf("live display got rate %d, want %d", r.Seq, seq)
				}
			default:
				t.Errorf("live display didn't get rate %d", seq)
			}
		}

		close(feed)
		<-done
		unsubFrozen()
		unsubLive()
		for range frozen {
		}
	})
}
