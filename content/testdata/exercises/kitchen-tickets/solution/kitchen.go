// Package kitchen runs a restaurant's kitchen display.
package kitchen

import (
	"context"
	"errors"
	"sync"
)

var ErrClosed = errors.New("kitchen: closed for the night")

// Ticket is one order from a table.
type Ticket struct {
	Table int
	Items []string
}

// Kitchen cooks tickets from a bounded rail with a fixed set of stations.
type Kitchen struct {
	rail chan Ticket
	quit chan struct{} // closed by Close: wakes Submits waiting for room

	mu      sync.Mutex
	closed  bool
	senders sync.WaitGroup // Submits that may still send on rail

	cookCtx     context.Context
	stopCooking context.CancelFunc
	stations    sync.WaitGroup
}

// Open starts stations goroutines that cook tickets with cook, taking
// them in turn from a rail that holds up to size tickets.
func Open(stations, size int, cook func(ctx context.Context, t Ticket)) *Kitchen {
	ctx, cancel := context.WithCancel(context.Background())
	k := &Kitchen{
		rail:        make(chan Ticket, size),
		quit:        make(chan struct{}),
		cookCtx:     ctx,
		stopCooking: cancel,
	}
	for range stations {
		k.stations.Go(func() {
			for t := range k.rail {
				if ctx.Err() != nil {
					continue // past the deadline: drop what's left
				}
				cook(ctx, t)
			}
		})
	}
	return k
}

// Submit puts t on the rail, waiting while it's full. It returns ctx.Err()
// if ctx is done first, and ErrClosed once Close has been called.
func (k *Kitchen) Submit(ctx context.Context, t Ticket) error {
	// Check and register under one lock, so Close can't slip in between:
	// once closed is set, no new sender gets past here.
	k.mu.Lock()
	if k.closed {
		k.mu.Unlock()
		return ErrClosed
	}
	k.senders.Add(1)
	k.mu.Unlock()
	defer k.senders.Done()

	select {
	case k.rail <- t:
		return nil
	case <-k.quit:
		return ErrClosed
	case <-ctx.Done():
		return ctx.Err()
	}
}

// Close stops taking tickets and waits for the stations to cook every
// accepted ticket. If ctx is done first, it cancels the cooking, drops the
// tickets not yet started, and returns ctx.Err() once the stations have
// stopped. Call it once.
func (k *Kitchen) Close(ctx context.Context) error {
	// Stop intake: new Submits see closed, waiting ones are woken by quit.
	k.mu.Lock()
	k.closed = true
	k.mu.Unlock()
	close(k.quit)
	// Only once no Submit can send any more is it safe to close the rail.
	// A waiting Submit may still win the race with quit and send; its
	// ticket is then on the rail before it closes, and gets cooked.
	k.senders.Wait()
	close(k.rail)

	// Drain, until the deadline.
	done := make(chan struct{})
	go func() {
		k.stations.Wait()
		close(done)
	}()
	select {
	case <-done:
		k.stopCooking()
		return nil
	case <-ctx.Done():
		k.stopCooking()
		<-done
		return ctx.Err()
	}
}
