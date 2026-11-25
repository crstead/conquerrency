package venue

import (
	"context"
	"slices"
	"time"
)

// retryDelay is how long Book waits before trying again when a room is
// held by another booking.
const retryDelay = 5 * time.Millisecond

// Planner books sets of rooms for events.
type Planner struct {
	Inv *Inventory
}

// Book books all of rooms for booking: the event needs every one of them
// or none. Many planners book at once, often for the same rooms.
func (p *Planner) Book(ctx context.Context, booking string, rooms []string) error {
	// Every booking holds its rooms in the same order, by name. Two
	// bookings that want the same rooms then go for the same one first:
	// one gets it and the other backs off holding nothing, so the first
	// can always hold the rest. Holding them in the order given, two
	// bookings listing the rooms in opposite orders each held one room,
	// failed on the other's, released, waited the same fixed delay and
	// did exactly the same again, for ever: each backed off for the other.
	rooms = slices.Sorted(slices.Values(rooms))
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
// releases the ones it got and reports false.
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
