package fx

import "sync"

// Rates looks up exchange rates for quotes. Concurrent lookups of the same
// pair share one call to fetch. Make one with NewRates.
type Rates struct {
	fetch func(pair string) (float64, error)

	mu    sync.Mutex
	calls map[string]*call // the calls in flight, by pair
}

// call is one call to fetch; rate and err are set before done is closed.
type call struct {
	done chan struct{}
	rate float64
	err  error
}

// NewRates returns Rates that asks the rates provider with fetch, for a
// pair such as "EUR/USD".
func NewRates(fetch func(pair string) (float64, error)) *Rates {
	return &Rates{fetch: fetch, calls: map[string]*call{}}
}

// Rate returns the exchange rate for pair. If a call to fetch for pair is
// already in flight, Rate waits for it and returns its result.
func (r *Rates) Rate(pair string) (float64, error) {
	r.mu.Lock()
	if c, ok := r.calls[pair]; ok {
		r.mu.Unlock()
		<-c.done
		return c.rate, c.err
	}
	c := &call{done: make(chan struct{})}
	r.calls[pair] = c
	r.mu.Unlock()

	c.rate, c.err = r.fetch(pair)

	// The call is over: take it out of the map, under the lock, so the
	// next Rate for this pair calls fetch again. Callers already waiting
	// hold c and still get its result when done is closed.
	r.mu.Lock()
	delete(r.calls, pair)
	r.mu.Unlock()
	close(c.done)
	return c.rate, c.err
}
