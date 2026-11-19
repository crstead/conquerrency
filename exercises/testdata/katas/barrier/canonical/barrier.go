// Package barrier makes a fixed number of goroutines wait for each other.
package barrier

import "sync"

// Barrier makes n goroutines wait until all of them have arrived. It can
// be used again and again, one round after another.
type Barrier struct {
	mu      sync.Mutex
	cond    *sync.Cond
	n       int
	arrived int
	gen     int // the current round
}

// New returns a Barrier for n goroutines (n >= 1).
func New(n int) *Barrier {
	b := &Barrier{n: n}
	b.cond = sync.NewCond(&b.mu)
	return b
}

// Wait blocks until n goroutines have called Wait in this round, then
// returns in all of them.
func (b *Barrier) Wait() {
	b.mu.Lock()
	defer b.mu.Unlock()
	gen := b.gen
	b.arrived++
	if b.arrived == b.n {
		b.arrived = 0
		b.gen++
		b.cond.Broadcast()
		return
	}
	for gen == b.gen {
		b.cond.Wait()
	}
}
