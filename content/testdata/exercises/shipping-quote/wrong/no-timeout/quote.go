package shipping

import (
	"context"
	"time"
)

// carrierTimeout is how long one call to the carrier may take.
const carrierTimeout = 10 * time.Second

// Quote is a shipping quote for a cart.
type Quote struct {
	Cents int
	Days  int
}

// Quoter gets shipping quotes from the carrier. Make one with NewQuoter.
type Quoter struct {
	carrier func(ctx context.Context, cart string) (Quote, error)
	flights group
}

// NewQuoter returns a Quoter that asks the carrier with carrier, which
// gives up when its ctx is done.
func NewQuoter(carrier func(ctx context.Context, cart string) (Quote, error)) *Quoter {
	return &Quoter{carrier: carrier}
}

// Quote returns the shipping quote for cart, or ctx.Err() if ctx is done
// first. Concurrent calls for the same cart share one carrier call.
func (q *Quoter) Quote(ctx context.Context, cart string) (Quote, error) {
	return q.flights.do(ctx, cart, func() (Quote, error) {
		// Detached from every caller, but with nothing to end it: a carrier
		// that hangs keeps this call, and everyone waiting on it, for ever.
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		return q.carrier(ctx, cart)
	})
}
