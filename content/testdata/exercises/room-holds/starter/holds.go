// Package rooms books an office's meeting rooms.
package rooms

import (
	"errors"
	"sync"
	"time"
)

// NoShowAfter is how long after a booking's start time the room is held
// for someone to check in. After that it's released for others.
const NoShowAfter = 10 * time.Minute

var ErrReleased = errors.New("rooms: booking released, nobody checked in")

// Holder holds booked rooms until someone checks in.
type Holder interface {
	// Book books room for a meeting starting at start.
	Book(room string, start time.Time)
	// CheckIn checks in to room's booking. It returns ErrReleased if the
	// booking has been released (or there is none).
	CheckIn(room string) error
	// Free reports whether room can be booked: it has no booking, or its
	// booking has been released.
	Free(room string) bool
	// Stop cancels every pending release.
	Stop()
}

// Holds is the Holder the booking app uses. When it releases a room, it
// calls onRelease so the wait list can be told.
type Holds struct {
	onRelease func(room string)

	mu       sync.Mutex
	bookings map[string]*booking
}

type booking struct {
	release   *time.Timer
	checkedIn bool
}

func NewHolds(onRelease func(room string)) *Holds {
	return &Holds{onRelease: onRelease, bookings: map[string]*booking{}}
}

func (h *Holds) Book(room string, start time.Time) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if old := h.bookings[room]; old != nil {
		old.release.Stop()
	}
	b := &booking{}
	b.release = time.AfterFunc(time.Until(start.Add(NoShowAfter)), func() {
		h.mu.Lock()
		if h.bookings[room] != b || b.checkedIn {
			h.mu.Unlock()
			return
		}
		delete(h.bookings, room)
		h.mu.Unlock()
		h.onRelease(room)
	})
	h.bookings[room] = b
}

func (h *Holds) CheckIn(room string) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	b := h.bookings[room]
	if b == nil {
		return ErrReleased
	}
	b.checkedIn = true
	b.release.Stop()
	return nil
}

func (h *Holds) Free(room string) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.bookings[room] == nil
}

func (h *Holds) Stop() {
	h.mu.Lock()
	defer h.mu.Unlock()
	for _, b := range h.bookings {
		b.release.Stop()
	}
}
