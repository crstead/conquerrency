package venue

import (
	"context"
	"time"
)

const retryDelay = 5 * time.Millisecond

type Planner struct {
	Inv *Inventory
}

// Keeps the rooms it has held and retries only the one it couldn't get:
// two bookings in opposite orders each keep one room and wait for the
// other's, until ctx ends.
func (p *Planner) Book(ctx context.Context, booking string, rooms []string) error {
	release := func(held []string) {
		for _, r := range held {
			p.Inv.Release(r, booking)
		}
	}
	for i := 0; i < len(rooms); {
		ok, err := p.Inv.TryHold(rooms[i], booking)
		if err != nil {
			release(rooms[:i])
			return err
		}
		if ok {
			i++
			continue
		}
		select {
		case <-ctx.Done():
			release(rooms[:i])
			return ctx.Err()
		case <-time.After(retryDelay):
		}
	}
	p.Inv.Confirm(booking, rooms)
	return nil
}
