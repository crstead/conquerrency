package scores

import (
	"fmt"
	"sync"
	"testing"
)

func TestStandingsAreASnapshot(t *testing.T) {
	b := NewBoard()
	defer b.Close()
	b.Add("owls", 3)
	b.Add("foxes", 5)
	snap := b.Standings()
	b.Add("owls", 10)
	b.Add("bears", 1)
	if snap["owls"] != 3 || snap["foxes"] != 5 || len(snap) != 2 {
		t.Errorf("standings taken earlier changed to %v after more points were added", snap)
	}
	if got := b.Standings(); got["owls"] != 13 || got["bears"] != 1 {
		t.Errorf("Standings = %v, want owls 13, bears 1", got)
	}
}

func TestCallerMayChangeItsCopy(t *testing.T) {
	b := NewBoard()
	defer b.Close()
	b.Add("owls", 3)
	snap := b.Standings()
	snap["owls"] = 1000
	delete(snap, "owls")
	snap["cheats"] = 99
	if got := b.Standings(); got["owls"] != 3 || len(got) != 1 {
		t.Errorf("after the caller changed its copy, Standings = %v, want owls 3 only", got)
	}
}

func TestEmptyBoard(t *testing.T) {
	b := NewBoard()
	defer b.Close()
	if got := b.Standings(); len(got) != 0 {
		t.Errorf("Standings of a new board = %v, want empty", got)
	}
}

func TestManyReadersAndWriters(t *testing.T) {
	b := NewBoard()
	defer b.Close()
	var wg sync.WaitGroup
	for i := range 8 {
		wg.Go(func() {
			for j := range 200 {
				b.Add(fmt.Sprintf("team-%d", (i+j)%5), 1)
			}
		})
	}
	for range 4 {
		wg.Go(func() {
			last := 0
			for range 100 {
				s := b.Standings()
				total := 0
				for _, p := range s {
					total += p
				}
				if total < last {
					t.Errorf("total points went down from %d to %d", last, total)
					return
				}
				last = total
				s["team-0"] = -1 // a reader scribbling on its own copy
			}
		})
	}
	wg.Wait()
	total := 0
	for _, p := range b.Standings() {
		total += p
	}
	if total != 1600 {
		t.Errorf("total points = %d, want 1600", total)
	}
}
