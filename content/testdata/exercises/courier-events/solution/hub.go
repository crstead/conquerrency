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

// sub is one subscriber. Its channel is only sent to, and closed, with
// sub.mu held, so a close can never come in the middle of a send; done
// lets unsubscribe stop a send that is waiting for room, so that it never
// has to wait for the grace period itself.
type sub struct {
	ch chan Event

	done     chan struct{}
	doneOnce sync.Once

	mu     sync.Mutex
	closed bool
}

func New(grace time.Duration) *Hub {
	return &Hub{grace: grace}
}

// Subscribe returns a channel of events, with room for buf, and a function
// that stops them and closes the channel.
func (h *Hub) Subscribe(buf int) (<-chan Event, func()) {
	s := &sub{ch: make(chan Event, buf), done: make(chan struct{})}
	h.mu.Lock()
	h.subs = append(h.subs, s)
	h.mu.Unlock()
	return s.ch, func() {
		h.mu.Lock()
		if i := slices.Index(h.subs, s); i >= 0 {
			h.subs = slices.Delete(h.subs, i, i+1)
		}
		h.mu.Unlock()
		s.doneOnce.Do(func() { close(s.done) }) // wake a waiting send
		s.mu.Lock()
		defer s.mu.Unlock()
		if !s.closed {
			s.closed = true
			close(s.ch)
		}
	}
}

// trySend delivers e if there's room, and reports false if the buffer is
// full.
func (s *sub) trySend(e Event) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return true // gone: nothing to deliver
	}
	select {
	case s.ch <- e:
		return true
	default:
		return false
	}
}

// send waits for room for e until expired is closed or the subscriber
// leaves.
func (s *sub) send(e Event, expired <-chan struct{}) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return
	}
	select {
	case s.ch <- e:
	case <-s.done:
	case <-expired:
	}
}

// Publish passes e on to every subscriber.
func (h *Hub) Publish(e Event) {
	// Copy the subscribers, so that the lock isn't held while waiting for
	// a slow one.
	h.mu.Lock()
	subs := slices.Clone(h.subs)
	h.mu.Unlock()

	// Everyone with room gets e at once.
	var slow []*sub
	for _, s := range subs {
		if !s.trySend(e) {
			slow = append(slow, s)
		}
	}
	if len(slow) == 0 {
		return
	}
	// The slow ones share one grace period, each waiting in its own
	// goroutine. Publish waits for them all, so that e reaches every
	// subscriber before the next event does.
	expired := make(chan struct{})
	timer := time.AfterFunc(h.grace, func() { close(expired) })
	defer timer.Stop()
	var wg sync.WaitGroup
	for _, s := range slow {
		wg.Go(func() { s.send(e, expired) })
	}
	wg.Wait()
}
