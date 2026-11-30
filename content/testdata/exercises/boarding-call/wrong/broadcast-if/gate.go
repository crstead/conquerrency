package gate

import (
	"slices"
	"sync"
)

// Gate holds passengers at a departure gate until boarding is open.
type Gate struct {
	mu      sync.Mutex
	cond    *sync.Cond
	open    bool
	boarded []string
}

func NewGate() *Gate {
	g := &Gate{}
	g.cond = sync.NewCond(&g.mu)
	return g
}

// Checks once: a passenger woken for any reason boards, even if boarding
// is on hold by the time it has the lock.
func (g *Gate) Board(passenger string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if !g.open {
		g.cond.Wait()
	}
	g.boarded = append(g.boarded, passenger)
}

func (g *Gate) Open() {
	g.mu.Lock()
	g.open = true
	g.mu.Unlock()
	g.cond.Broadcast()
}

// Hold pauses boarding, for instance while the jet bridge is checked.
// Passengers who reach the gate meanwhile wait until it opens again.
func (g *Gate) Hold() {
	g.mu.Lock()
	g.open = false
	g.mu.Unlock()
}

// Boarded returns the passengers on board, in the order they boarded.
func (g *Gate) Boarded() []string {
	g.mu.Lock()
	defer g.mu.Unlock()
	return slices.Clone(g.boarded)
}
