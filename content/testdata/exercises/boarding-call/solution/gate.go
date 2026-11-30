package gate

import (
	"slices"
	"sync"
)

// Gate holds passengers at a departure gate until boarding is open.
type Gate struct {
	mu      sync.Mutex
	cond    *sync.Cond // broadcast when boarding opens
	open    bool
	boarded []string
}

func NewGate() *Gate {
	g := &Gate{}
	g.cond = sync.NewCond(&g.mu)
	return g
}

// Board waits until boarding is open, then boards the passenger.
func (g *Gate) Board(passenger string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	// A loop, not an if: waking up only means something changed, and by
	// the time this goroutine has the lock again boarding may be on hold.
	for !g.open {
		g.cond.Wait()
	}
	g.boarded = append(g.boarded, passenger)
}

// Open opens boarding, or resumes it after a Hold.
func (g *Gate) Open() {
	g.mu.Lock()
	g.open = true
	g.mu.Unlock()
	// Every waiting passenger may now board, so wake them all: Signal
	// would wake just one, and the rest would wait for ever.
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
