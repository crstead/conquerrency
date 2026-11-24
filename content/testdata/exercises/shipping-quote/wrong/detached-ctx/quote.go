package shipping

import (
	"context"
	"time"
)

const carrierTimeout = 10 * time.Second

type Quote struct {
	Cents int
	Days  int
}

type Quoter struct {
	carrier func(ctx context.Context, cart string) (Quote, error)
	flights group
}

func NewQuoter(carrier func(ctx context.Context, cart string) (Quote, error)) *Quoter {
	return &Quoter{carrier: carrier}
}

// The carrier call no longer ends when its starter leaves, but no caller
// can leave either: they all wait for the carrier.
func (q *Quoter) Quote(ctx context.Context, cart string) (Quote, error) {
	return q.flights.do(cart, func() (Quote, error) {
		ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), carrierTimeout)
		defer cancel()
		return q.carrier(ctx, cart)
	})
}
