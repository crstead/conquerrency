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

// Forgets failed calls only, so a rate that was fetched once is kept for
// ever.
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
	if c.err != nil {
		r.mu.Lock()
		delete(r.calls, pair)
		r.mu.Unlock()
	}
	close(c.done)
	return c.rate, c.err
}
