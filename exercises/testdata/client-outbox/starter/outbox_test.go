package chat

import (
	"fmt"
	"slices"
	"testing"
	"testing/synctest"
)

func TestHubNeverWaits(t *testing.T) {
	// synctest reports a deadlock immediately instead of hanging.
	synctest.Test(t, func(t *testing.T) {
		in := make(chan string)
		out := Outbox(in)

		// The client is busy and reads nothing while the hub sends.
		var want []string
		for i := range 100 {
			m := fmt.Sprintf("msg %d", i)
			in <- m
			want = append(want, m)
		}
		close(in)

		var got []string
		for m := range out {
			got = append(got, m)
		}
		if !slices.Equal(got, want) {
			t.Errorf("got %d messages %q, want the 100 sent, in order", len(got), got)
		}
	})
}
