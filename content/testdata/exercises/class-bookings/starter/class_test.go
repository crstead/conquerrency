package bookings

import (
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestPopularClassOpens(t *testing.T) {
	c := NewClass(12, func(string) error {
		time.Sleep(10 * time.Millisecond) // the card payment
		return nil
	})
	var got atomic.Int64
	var wg sync.WaitGroup
	for i := range 20 {
		wg.Go(func() {
			if c.Book(fmt.Sprint("customer-", i)) == nil {
				got.Add(1)
			}
		})
	}
	wg.Wait()
	if got.Load() != 12 || c.Booked() != 12 {
		t.Errorf("%d customers got a place and Booked() = %d, want 12 and 12", got.Load(), c.Booked())
	}
}
