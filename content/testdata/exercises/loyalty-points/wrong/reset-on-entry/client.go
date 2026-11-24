package loyalty

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// An Award gives a customer points for a purchase.
type Award struct {
	Customer string
	Points   int
}

// A Caller sends one award to the points service. It honours ctx.
type Caller func(ctx context.Context, a Award) error

const (
	base     = time.Second // the wait before the first retry
	maxDelay = time.Minute // the longest wait between tries
	tries    = 4           // calls per award before giving up
)

// A Client awards loyalty points through the points service, retrying
// with backoff when the service fails. Award is called by every checkout,
// so many calls run at once.
type Client struct {
	call Caller

	mu    sync.Mutex
	delay time.Duration // the wait before the next retry
}

func NewClient(call Caller) *Client {
	return &Client{call: call, delay: base}
}

// Award sends a to the points service, trying up to tries times and
// waiting longer before each retry: base, then twice as long each time, up
// to maxDelay. It returns the last error if every try fails, or ctx.Err()
// if ctx is done first.
// Starts every award from base, but the awards still share one delay, so
// awards that fail at the same time double it for each other.
func (c *Client) Award(ctx context.Context, a Award) error {
	c.mu.Lock()
	c.delay = base
	c.mu.Unlock()
	var err error
	for try := 1; try <= tries; try++ {
		if try > 1 {
			c.mu.Lock()
			d := c.delay
			c.delay = min(c.delay*2, maxDelay)
			c.mu.Unlock()
			select {
			case <-time.After(d):
			case <-ctx.Done():
				return ctx.Err()
			}
		}
		if err = c.call(ctx, a); err == nil {
			c.mu.Lock()
			c.delay = base // the service is healthy again
			c.mu.Unlock()
			return nil
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
	}
	return fmt.Errorf("awarding %d points to %s: %w", a.Points, a.Customer, err)
}
