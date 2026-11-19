// Package barrier makes a fixed number of goroutines wait for each other.
package barrier

// Barrier makes n goroutines wait until all of them have arrived. It can
// be used again and again, one round after another.
type Barrier struct {
}

// New returns a Barrier for n goroutines (n >= 1).
func New(n int) *Barrier {
	return &Barrier{}
}

// Wait blocks until n goroutines have called Wait in this round, then
// returns in all of them.
func (b *Barrier) Wait() {
}
