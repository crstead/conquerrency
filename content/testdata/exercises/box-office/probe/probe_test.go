package main

import (
	"slices"
	"sync"
	"testing"
)

// Book goes through the owner, so every seat is sold once.
func TestSeatsAreUnique(t *testing.T) {
	h := NewHall(40)
	defer h.Close()
	seats := make([]int, 50)
	var wg sync.WaitGroup
	for i := range seats {
		wg.Go(func() { seats[i] = h.Book() })
	}
	wg.Wait()
	slices.Sort(seats)
	for i, s := range seats[:10] {
		if s != 0 {
			t.Fatalf("seats[%d] = %d, want 10 customers turned away", i, s)
		}
	}
	for i, s := range seats[10:] {
		if s != i+1 {
			t.Fatalf("sold seats %v, want 1 to 40 once each", seats[10:])
		}
	}
}

// A Book after Close sends on the closed request channel.
func TestBookAfterClosePanics(t *testing.T) {
	h := NewHall(10)
	h.Close()
	defer func() {
		if r := recover(); r == nil {
			t.Error("Book after Close didn't panic")
		} else if s, ok := r.(error); !ok || s.Error() != "send on closed channel" {
			t.Errorf("Book after Close panicked with %v, want send on closed channel", r)
		}
	}()
	h.Book()
}

// The board reads h.sold in its own goroutine while serve writes it: the
// race detector reports it.
func TestRunRaces(t *testing.T) {
	if seated, turnedAway := run(); seated != 40 || turnedAway != 10 {
		t.Errorf("run() = %d, %d, want 40, 10", seated, turnedAway)
	}
}
