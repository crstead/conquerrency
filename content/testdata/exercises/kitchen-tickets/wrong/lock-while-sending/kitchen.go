// Package kitchen runs a restaurant's kitchen display.
package kitchen

import (
	"context"
	"errors"
	"sync"
)

var ErrClosed = errors.New("kitchen: closed for the night")

type Ticket struct {
	Table int
	Items []string
}

// Holds the mutex while waiting for room, so Close can't close the rail
// under a waiting Submit; but Close now waits behind it, and the waiting
// Submit doesn't return until there's room.
type Kitchen struct {
	rail chan Ticket

	mu     sync.Mutex
	closed bool

	cookCtx     context.Context
	stopCooking context.CancelFunc
	stations    sync.WaitGroup
}

func Open(stations, size int, cook func(ctx context.Context, t Ticket)) *Kitchen {
	ctx, cancel := context.WithCancel(context.Background())
	k := &Kitchen{rail: make(chan Ticket, size), cookCtx: ctx, stopCooking: cancel}
	for range stations {
		k.stations.Go(func() {
			for t := range k.rail {
				if ctx.Err() != nil {
					continue
				}
				cook(ctx, t)
			}
		})
	}
	return k
}

func (k *Kitchen) Submit(ctx context.Context, t Ticket) error {
	k.mu.Lock()
	defer k.mu.Unlock()
	if k.closed {
		return ErrClosed
	}
	select {
	case k.rail <- t:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (k *Kitchen) Close(ctx context.Context) error {
	k.mu.Lock()
	k.closed = true
	k.mu.Unlock()
	close(k.rail)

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
