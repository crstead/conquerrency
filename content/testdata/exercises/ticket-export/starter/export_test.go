package export

import (
	"context"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

func TestRedactEveryTicket(t *testing.T) {
	// synctest uses a fake clock, reports a deadlock immediately instead of
	// hanging, and fails with "blocked goroutines remain" if anything the
	// test started is stuck when it ends.
	synctest.Test(t, func(t *testing.T) {
		var mu sync.Mutex
		left := []Ticket{{1, "call 555-0100"}, {2, "mail ann@example.com"}, {3, "thanks"}}
		next := func() (Ticket, bool) {
			time.Sleep(100 * time.Millisecond) // the cursor is slow
			mu.Lock()
			defer mu.Unlock()
			if len(left) == 0 {
				return Ticket{}, false
			}
			t := left[0]
			left = left[1:]
			return t, true
		}
		redact := func(t Ticket) Ticket {
			t.Body = strings.ReplaceAll(t.Body, "555-0100", "[phone]")
			return t
		}
		var got []int
		for tk := range Redact(context.Background(), next, 2, redact) {
			got = append(got, tk.ID)
		}
		slices.Sort(got)
		if want := []int{1, 2, 3}; !slices.Equal(got, want) {
			t.Errorf("got tickets %v, want %v", got, want)
		}
	})
}
