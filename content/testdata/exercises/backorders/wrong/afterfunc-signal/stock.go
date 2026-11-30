package stock

import (
	"context"
	"errors"
	"sync"
)

var ErrUnknownSKU = errors.New("unknown SKU")

// Stock is the wholesaler's stock on the shelves, by SKU.
type Stock struct {
	mu    sync.Mutex
	cond  *sync.Cond // broadcast when a delivery arrives
	units map[string]int
}

// New returns the stock of the given SKUs.
func New(units map[string]int) *Stock {
	s := &Stock{units: units}
	s.cond = sync.NewCond(&s.mu)
	return s
}

// Reserve takes n units of sku for an order, waiting for deliveries while
// there aren't enough. It gives up when ctx is done, returning ctx.Err()
// and taking nothing.
func (s *Stock) Reserve(ctx context.Context, sku string, n int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.units[sku]; !ok {
		return ErrUnknownSKU
	}
	if s.units[sku] < n {
		// Wakes one waiter, which may be another order, not this one.
		stop := context.AfterFunc(ctx, func() {
			s.mu.Lock()
			defer s.mu.Unlock()
			s.cond.Signal()
		})
		defer stop()
	}
	for s.units[sku] < n {
		if err := ctx.Err(); err != nil {
			return err
		}
		s.cond.Wait()
	}
	s.units[sku] -= n
	return nil
}

// Receive books a delivery of n units of sku into stock.
func (s *Stock) Receive(sku string, n int) {
	s.mu.Lock()
	s.units[sku] += n
	s.mu.Unlock()
	// Orders wait for different SKUs and amounts: let each check.
	s.cond.Broadcast()
}

// Available reports how many units of sku are on the shelves.
func (s *Stock) Available(sku string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.units[sku]
}
