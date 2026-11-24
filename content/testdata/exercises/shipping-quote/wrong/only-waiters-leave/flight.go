package shipping

import (
	"context"
	"sync"
)

type call struct {
	done chan struct{}
	q    Quote
	err  error
}

type group struct {
	mu    sync.Mutex
	calls map[string]*call
}

// Waiters can leave, but the caller that started the call runs it itself
// and so can't, however long the carrier takes.
func (g *group) do(ctx context.Context, cart string, fn func() (Quote, error)) (Quote, error) {
	g.mu.Lock()
	if c, ok := g.calls[cart]; ok {
		g.mu.Unlock()
		select {
		case <-c.done:
			return c.q, c.err
		case <-ctx.Done():
			return Quote{}, ctx.Err()
		}
	}
	if g.calls == nil {
		g.calls = map[string]*call{}
	}
	c := &call{done: make(chan struct{})}
	g.calls[cart] = c
	g.mu.Unlock()

	c.q, c.err = fn()

	g.mu.Lock()
	delete(g.calls, cart)
	g.mu.Unlock()
	close(c.done)
	return c.q, c.err
}
