// Package tracking passes parcel tracking events on to the courier's
// partner integrations.
package tracking

import (
	"slices"
	"sync"
	"time"
)

// Event is a tracking event: a parcel was scanned somewhere.
type Event struct {
	Parcel string
	Seq    int // increases with every event published
	Status string
}

// Hub passes every tracking event on to the partner integrations that
// subscribe: online shops, the customer app, the returns service. A
// partner whose buffer is full gets a grace period to make room before it
// misses an event.
type Hub struct {
	grace time.Duration

	mu   sync.Mutex
	subs []*sub
}

type sub struct {
	ch chan Event
}

func New(grace time.Duration) *Hub {
	return &Hub{grace: grace}
}

// Subscribe returns a channel of events, with room for buf, and a function
// that stops them and closes the channel.
func (h *Hub) Subscribe(buf int) (<-chan Event, func()) {
	s := &sub{ch: make(chan Event, buf)}
	h.mu.Lock()
	h.subs = append(h.subs, s)
	h.mu.Unlock()
	return s.ch, func() {
		h.mu.Lock()
		defer h.mu.Unlock()
		if i := slices.Index(h.subs, s); i >= 0 {
			h.subs = slices.Delete(h.subs, i, i+1)
			close(s.ch)
		}
	}
}

// Publish passes e on to every subscriber.
func (h *Hub) Publish(e Event) {
	// Copy the subscribers, so that the lock isn't held while waiting for
	// a slow one: Subscribe and unsubscribe mustn't wait for that.
	h.mu.Lock()
	subs := slices.Clone(h.subs)
	h.mu.Unlock()
	for _, s := range subs {
		h.mu.Lock()
		gone := !slices.Contains(h.subs, s)
		h.mu.Unlock()
		if gone {
			continue // unsubscribed since the copy: its channel is closed
		}
		select {
		case s.ch <- e:
		case <-time.After(h.grace): // still full: it misses e
		}
	}
}
