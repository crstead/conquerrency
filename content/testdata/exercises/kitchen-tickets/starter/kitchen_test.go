package kitchen

import (
	"context"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

func TestCloseCooksAcceptedTickets(t *testing.T) {
	// synctest runs this on a fake clock, so it takes no real time.
	synctest.Test(t, func(t *testing.T) {
		var mu sync.Mutex
		var cooked []int
		k := Open(2, 4, func(ctx context.Context, tk Ticket) {
			time.Sleep(8 * time.Minute)
			mu.Lock()
			cooked = append(cooked, tk.Table)
			mu.Unlock()
		})
		for table := 1; table <= 3; table++ {
			if err := k.Submit(context.Background(), Ticket{Table: table, Items: []string{"risotto"}}); err != nil {
				t.Fatalf("Submit(table %d) = %v", table, err)
			}
		}
		ctx, cancel := context.WithTimeout(context.Background(), time.Hour)
		defer cancel()
		if err := k.Close(ctx); err != nil {
			t.Errorf("Close = %v, want nil", err)
		}
		mu.Lock()
		defer mu.Unlock()
		if len(cooked) != 3 {
			t.Errorf("%d of 3 tickets cooked when Close returned", len(cooked))
		}
	})
}
