package venue

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

// bookAll starts every booking at the same moment, each with a second to
// finish, and returns their errors and how long the last one took (in the
// bubble's fake time).
func bookAll(t *testing.T, p *Planner, wants map[string][]string) (map[string]error, time.Duration) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()
	start := time.Now()
	var mu sync.Mutex
	errs := map[string]error{}
	var wg sync.WaitGroup
	for id, rooms := range wants {
		wg.Go(func() {
			err := p.Book(ctx, id, rooms)
			mu.Lock()
			errs[id] = err
			mu.Unlock()
		})
	}
	wg.Wait()
	return errs, time.Since(start)
}

// checkOutcome checks that every booking either got all its rooms or
// returned ErrBooked, that at least one got its rooms, and that no holds
// are left.
func checkOutcome(t *testing.T, p *Planner, wants map[string][]string, errs map[string]error, took time.Duration) {
	t.Helper()
	won := 0
	for id, rooms := range wants {
		switch err := errs[id]; {
		case err == nil:
			won++
			for _, r := range rooms {
				if by := p.Inv.BookedBy(r); by != id {
					t.Errorf("%s returned nil but %s is booked by %q", id, r, by)
				}
			}
		case errors.Is(err, ErrBooked):
		default:
			t.Errorf("%s returned %v after %v; bookings started at the same moment should each confirm or get ErrBooked, well within a second", id, err, took)
		}
	}
	if won == 0 {
		t.Errorf("none of %d bookings got its rooms", len(wants))
	}
	if n := p.Inv.Holds(); n != 0 {
		t.Errorf("%d holds left after every Book returned, want 0", n)
	}
	if took > 500*time.Millisecond {
		t.Errorf("the bookings took %v to finish, want well within a second", took)
	}
}

// Two planners want the hall and the garden, listing them in opposite
// orders.
func TestOppositeOrders(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p := &Planner{Inv: NewInventory()}
		wants := map[string][]string{
			"gala":    {"hall", "garden"},
			"wedding": {"garden", "hall"},
		}
		errs, took := bookAll(t, p, wants)
		checkOutcome(t, p, wants, errs, took)
	})
}

// Three bookings in a ring: each shares one room with each of the others.
func TestRing(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p := &Planner{Inv: NewInventory()}
		wants := map[string][]string{
			"gala":    {"hall", "garden"},
			"wedding": {"garden", "terrace"},
			"launch":  {"terrace", "hall"},
		}
		errs, took := bookAll(t, p, wants)
		checkOutcome(t, p, wants, errs, took)
	})
}

// Several pairs of opposite bookings at once, on different rooms: one of
// each pair gets its rooms.
func TestManyPairs(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p := &Planner{Inv: NewInventory()}
		wants := map[string][]string{}
		for i := range 4 {
			a, b, c := fmt.Sprintf("hall-%d", i), fmt.Sprintf("garden-%d", i), fmt.Sprintf("bar-%d", i)
			wants[fmt.Sprintf("gala-%d", i)] = []string{a, b, c}
			wants[fmt.Sprintf("wedding-%d", i)] = []string{c, b, a}
		}
		errs, took := bookAll(t, p, wants)
		checkOutcome(t, p, wants, errs, took)
		won := 0
		for _, err := range errs {
			if err == nil {
				won++
			}
		}
		if won != 4 {
			t.Errorf("%d bookings got their rooms, want one of each of the 4 pairs", won)
		}
	})
}

// A room held by a booking that never finishes: Book gives up when ctx
// ends and leaves nothing of its own held.
func TestGivesUpOnCancel(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p := &Planner{Inv: NewInventory()}
		if ok, err := p.Inv.TryHold("hall", "stuck"); !ok || err != nil {
			t.Fatalf("TryHold = %v, %v", ok, err)
		}
		for _, rooms := range [][]string{{"garden", "hall"}, {"hall", "garden"}} {
			ctx, cancel := context.WithTimeout(t.Context(), 50*time.Millisecond)
			err := p.Book(ctx, "gala", rooms)
			cancel()
			if !errors.Is(err, context.DeadlineExceeded) {
				t.Fatalf("Book(%v) with the hall held elsewhere: got %v, want context.DeadlineExceeded", rooms, err)
			}
			if n := p.Inv.Holds(); n != 1 {
				t.Fatalf("Book(%v) gave up leaving %d holds, want only the other booking's 1", rooms, n)
			}
		}
	})
}

// A room already booked: ErrBooked, whichever position it's in, and no
// holds left.
func TestAlreadyBooked(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p := &Planner{Inv: NewInventory()}
		ctx := t.Context()
		if err := p.Book(ctx, "gala", []string{"garden"}); err != nil {
			t.Fatal(err)
		}
		for _, rooms := range [][]string{{"hall", "garden", "terrace"}, {"garden", "hall"}, {"terrace", "hall", "garden"}} {
			if err := p.Book(ctx, "wedding", rooms); !errors.Is(err, ErrBooked) {
				t.Fatalf("Book(%v) with the garden booked: got %v, want ErrBooked", rooms, err)
			}
			if n := p.Inv.Holds(); n != 0 {
				t.Fatalf("Book(%v) returned ErrBooked leaving %d holds, want 0", rooms, n)
			}
		}
		if by := p.Inv.BookedBy("garden"); by != "gala" {
			t.Fatalf("garden is booked by %q, want gala", by)
		}
	})
}
