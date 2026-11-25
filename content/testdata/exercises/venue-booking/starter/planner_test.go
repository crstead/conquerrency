package venue

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"
)

func TestBookAndRebook(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithTimeout(t.Context(), time.Second)
		defer cancel()
		p := &Planner{Inv: NewInventory()}
		if err := p.Book(ctx, "gala", []string{"hall", "garden"}); err != nil {
			t.Fatalf("booking free rooms: %v", err)
		}
		if p.Inv.BookedBy("hall") != "gala" || p.Inv.BookedBy("garden") != "gala" {
			t.Fatalf("hall is booked by %q and garden by %q, want gala for both",
				p.Inv.BookedBy("hall"), p.Inv.BookedBy("garden"))
		}
		if err := p.Book(ctx, "wedding", []string{"terrace", "garden"}); !errors.Is(err, ErrBooked) {
			t.Fatalf("booking the garden again: got %v, want ErrBooked", err)
		}
		if n := p.Inv.Holds(); n != 0 {
			t.Fatalf("%d holds left after a failed booking, want 0", n)
		}
	})
}
