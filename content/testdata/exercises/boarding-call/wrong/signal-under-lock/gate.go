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

func (g *Gate) Board(passenger string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	for !g.open {
		g.cond.Wait()
	}
	g.boarded = append(g.boarded, passenger)
}

// Signals while holding the lock, but still wakes only one passenger.
func (g *Gate) Open() {
	g.mu.Lock()
	g.open = true
	g.cond.Signal()
	g.mu.Unlock()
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
