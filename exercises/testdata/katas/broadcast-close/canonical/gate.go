// Package gate holds goroutines back until a single signal releases them all.
package gate

// Gate is a one-shot signal: goroutines Wait until it is opened. It is
// safe for concurrent use.
type Gate struct {
	open chan struct{}
}

// NewGate returns a Gate that isn't open yet.
func NewGate() *Gate {
	return &Gate{open: make(chan struct{})}
}

// Wait blocks until g is open.
func (g *Gate) Wait() {
	<-g.open
}

// Open opens g, releasing every goroutine in Wait. It never blocks. Call it
// at most once.
func (g *Gate) Open() {
	close(g.open)
}
