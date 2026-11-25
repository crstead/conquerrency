package menu

import (
	"sync"
	"testing"
)

func TestBusyEvening(t *testing.T) {
	b := NewBoard(map[string]Item{"soup": {Price: 450}, "pie": {Price: 1150}})
	var wg sync.WaitGroup
	for range 4 { // the tills
		wg.Go(func() {
			for range 200 {
				total := 0
				for _, it := range b.Current().Items {
					if !it.SoldOut {
						total += it.Price
					}
				}
				_ = total
			}
		})
	}
	wg.Go(func() { // the kitchen
		for i := range 200 {
			b.Set("pie", Item{Price: 1150, SoldOut: i%2 == 0})
		}
	})
	wg.Wait()
	if v := b.Current().Version; v != 200 {
		t.Errorf("Version after 200 changes = %d, want 200", v)
	}
}
