package loyalty

import (
	"context"
	"fmt"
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
}

func NewClient(call Caller) *Client {
	return &Client{call: call}
}

// Award sends a to the points service, trying up to tries times and
// waiting longer before each retry: base, then twice as long each time, up
// to maxDelay. It returns the last error if every try fails, or ctx.Err()
// if ctx is done first.
func (c *Client) Award(ctx context.Context, a Award) error {
	// The backoff belongs to this award's run of failures, so it's a local
	// variable: other awards failing at the same time mustn't make this
	// one wait longer.
	delay := base
	var err error
	for try := 1; try <= tries; try++ {
		if try > 1 {
			select {
			case <-time.After(delay):
			case <-ctx.Done():
				return ctx.Err()
			}
			delay = min(delay*2, maxDelay)
		}
		if err = c.call(ctx, a); err == nil {
			return nil
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
	}
	return fmt.Errorf("awarding %d points to %s: %w", a.Points, a.Customer, err)
}
