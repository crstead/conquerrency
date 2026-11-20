package scores

import (
	"fmt"
	"sync"
	"testing"
)

func TestStandingsWhileScoring(t *testing.T) {
	b := NewBoard()
	defer b.Close()

	var wg sync.WaitGroup
	for i := range 4 { // the quizmasters' tablets
		wg.Go(func() {
			for range 100 {
				b.Add(fmt.Sprintf("team-%d", i), 1)
			}
		})
	}
	wg.Go(func() { // the screen behind the bar
		for range 50 {
			total := 0
			for _, points := range b.Standings() {
				total += points
			}
			if total > 400 {
				t.Errorf("standings add up to %d points, more than were ever given", total)
			}
		}
	})
	wg.Wait()

	for team, points := range b.Standings() {
		if points != 100 {
			t.Errorf("%s has %d points, want 100", team, points)
		}
	}
}
