package venue

import (
	"context"
	"time"
)

// retryDelay is how long Book waits before trying again when a room is
// held by another booking.
const retryDelay = 50 * time.Millisecond

// Planner books sets of rooms for events.
type Planner struct {
	Inv *Inventory
}

// A longer fixed delay between attempts: two bookings that collided still
// wait exactly as long as each other, so they collide again.
//
// Book books all of rooms for booking: the event needs every one of them
// or none. Many planners book at once, often for the same rooms.
func (p *Planner) Book(ctx context.Context, booking string, rooms []string) error {
	for {
		held, err := p.holdAll(booking, rooms)
		if err != nil {
			return err
		}
		if held {
			p.Inv.Confirm(booking, rooms)
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(retryDelay):
		}
	}
}

// holdAll tries to hold every room. If one is held by another booking, it
// releases the ones it got and reports false, rather than keep them while
// it waits: two bookings must never wait for each other for ever.
func (p *Planner) holdAll(booking string, rooms []string) (bool, error) {
	for i, room := range rooms {
		ok, err := p.Inv.TryHold(room, booking)
		if err != nil || !ok {
			for _, r := range rooms[:i] {
				p.Inv.Release(r, booking)
			}
			return false, err
		}
	}
	return true, nil
}
