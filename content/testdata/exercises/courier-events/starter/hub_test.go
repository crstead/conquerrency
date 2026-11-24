package tracking

import (
	"testing"
	"testing/synctest"
	"time"
)

func TestEventsInOrder(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		h := New(time.Second)
		ch, unsubscribe := h.Subscribe(10)
		for seq := 1; seq <= 5; seq++ {
			h.Publish(Event{Parcel: "JD014600006281", Seq: seq, Status: "in transit"})
		}
		unsubscribe()
		want := 1
		for e := range ch {
			if e.Seq != want {
				t.Errorf("got event %d, want %d", e.Seq, want)
			}
			want++
		}
		if want != 6 {
			t.Errorf("got %d events, want 5", want-1)
		}
	})
}
