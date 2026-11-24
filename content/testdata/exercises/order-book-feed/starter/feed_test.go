package marketdata

import (
	"testing"
	"testing/synctest"
)

func TestUpdatesInOrder(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := New()
		ch, unsubscribe := f.Subscribe(100)
		for seq := 1; seq <= 50; seq++ {
			f.Publish(Update{Symbol: "ACME", Seq: seq, Bid: 10_000 + int64(seq), Ask: 10_010 + int64(seq)})
		}
		synctest.Wait()
		for want := 1; want <= 50; want++ {
			select {
			case u := <-ch:
				if u.Seq != want {
					t.Fatalf("update %d arrived where %d should have", u.Seq, want)
				}
			default:
				t.Fatalf("update %d never arrived", want)
			}
		}
		unsubscribe()
	})
}
