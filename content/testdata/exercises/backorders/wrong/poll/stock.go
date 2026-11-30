package stock

import (
	"context"
	"errors"
	"sync"
	"time"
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
	// Polls: notices a cancellation or a delivery up to 100ms late.
	for s.units[sku] < n {
		if err := ctx.Err(); err != nil {
			return err
		}
		s.mu.Unlock()
		time.Sleep(100 * time.Millisecond)
		s.mu.Lock()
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
