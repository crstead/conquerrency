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

// Relay queues events and delivers them with a fixed pool of workers.
type Relay struct {
	mu      sync.Mutex
	closed  bool
	queue   chan Event
	workers sync.WaitGroup
}

// NewRelay starts workers goroutines that deliver queued events with
// deliver. The queue holds up to size events.
func NewRelay(workers, size int, deliver func(Event)) *Relay {
	r := &Relay{queue: make(chan Event, size)}
	for range workers {
		r.workers.Go(func() {
			// The range drains the queue before it ends, so queued
			// events are delivered too.
			for e := range r.queue {
				deliver(e)
			}
		})
	}
	return r
}

// Submit queues e without blocking. It returns ErrFull if the queue is
// full and ErrClosed once Shutdown has been called.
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

// Shutdown stops the relay taking events and returns once every event it
// accepted has been delivered.
func (r *Relay) Shutdown() {
	// Stop intake: under the mutex, so no Submit is between its check and
	// its send when the queue is closed.
	r.mu.Lock()
	if !r.closed {
		r.closed = true
		close(r.queue)
	}
	r.mu.Unlock()
	// Drain: every call waits, not just the first, and not while holding
	// the mutex.
	r.workers.Wait()
}
