package venue

import "context"

// Planner books sets of rooms for events.
type Planner struct {
	Inv *Inventory
}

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
		// Try again straight away rather than waiting.
		if err := ctx.Err(); err != nil {
			return err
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
