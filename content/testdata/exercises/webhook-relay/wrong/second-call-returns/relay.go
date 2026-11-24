// Package webhook delivers events to customers' webhook endpoints.
package webhook

import (
	"errors"
	"sync"
)

var (
	ErrFull   = errors.New("webhook: queue is full")
	ErrClosed = errors.New("webhook: relay is shut down")
)

// Event is one notification for a customer's endpoint.
type Event struct {
	ID  string
	URL string
}

// Waits for the workers, but only in the first call: a second Shutdown
// returns at once while events are still being delivered.
type Relay struct {
	mu      sync.Mutex
	closed  bool
	queue   chan Event
	workers sync.WaitGroup
}

func NewRelay(workers, size int, deliver func(Event)) *Relay {
	r := &Relay{queue: make(chan Event, size)}
	for range workers {
		r.workers.Go(func() {
			for e := range r.queue {
				deliver(e)
			}
		})
	}
	return r
}

func (r *Relay) Submit(e Event) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.closed {
		return ErrClosed
	}
	select {
	case r.queue <- e:
		return nil
	default:
		return ErrFull
	}
}

func (r *Relay) Shutdown() {
	r.mu.Lock()
	if r.closed {
		r.mu.Unlock()
		return
	}
	r.closed = true
	close(r.queue)
	r.mu.Unlock()
	r.workers.Wait()
}
