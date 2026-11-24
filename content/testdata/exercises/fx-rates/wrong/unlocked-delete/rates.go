package fx

import "sync"

type Rates struct {
	fetch func(pair string) (float64, error)

	mu    sync.Mutex
	calls map[string]*call
}

type call struct {
	done chan struct{}
	rate float64
	err  error
}

func NewRates(fetch func(pair string) (float64, error)) *Rates {
	return &Rates{fetch: fetch, calls: map[string]*call{}}
}

// Deletes the finished call without the lock: a data race on the map with
// every other pair's lookups.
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
	delete(r.calls, pair)
	close(c.done)
	return c.rate, c.err
}
