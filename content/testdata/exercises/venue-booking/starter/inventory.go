package venue

import (
	"errors"
	"sync"
	"time"
)

var ErrBooked = errors.New("room already booked")

// callTime is how long each call to the inventory service takes.
const callTime = time.Millisecond

// Inventory stands in for the venue's inventory service. A booking first
// places temporary holds on rooms, then confirms them all at once. Every
// call is a round trip to the service and takes callTime.
type Inventory struct {
	mu     sync.Mutex
	holds  map[string]string // room -> booking holding it
	booked map[string]string // room -> booking it's confirmed for
}

func NewInventory() *Inventory {
	return &Inventory{holds: map[string]string{}, booked: map[string]string{}}
}

// TryHold places a hold on room for booking. It returns false if another
// booking holds the room, and ErrBooked if the room is already booked. It
// never waits for a hold to go.
func (inv *Inventory) TryHold(room, booking string) (bool, error) {
	time.Sleep(callTime)
	inv.mu.Lock()
	defer inv.mu.Unlock()
	if _, ok := inv.booked[room]; ok {
		return false, ErrBooked
	}
	if h, ok := inv.holds[room]; ok && h != booking {
		return false, nil
	}
	inv.holds[room] = booking
	return true, nil
}

// Release drops booking's hold on room, if it has one.
func (inv *Inventory) Release(room, booking string) {
	time.Sleep(callTime)
	inv.mu.Lock()
	defer inv.mu.Unlock()
	if inv.holds[room] == booking {
		delete(inv.holds, room)
	}
}

// Confirm turns booking's holds on rooms into a booking.
func (inv *Inventory) Confirm(booking string, rooms []string) {
	time.Sleep(callTime)
	inv.mu.Lock()
	defer inv.mu.Unlock()
	for _, r := range rooms {
		if inv.holds[r] == booking {
			delete(inv.holds, r)
			inv.booked[r] = booking
		}
	}
}

// BookedBy reports which booking a room is confirmed for, or "".
func (inv *Inventory) BookedBy(room string) string {
	inv.mu.Lock()
	defer inv.mu.Unlock()
	return inv.booked[room]
}

// Holds reports how many temporary holds there are.
func (inv *Inventory) Holds() int {
	inv.mu.Lock()
	defer inv.mu.Unlock()
	return len(inv.holds)
}
