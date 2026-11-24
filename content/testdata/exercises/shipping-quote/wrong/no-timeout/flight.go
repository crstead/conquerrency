package shipping

import (
	"context"
	"sync"
)

// call is one carrier call in flight; q and err are set before done is
// closed.
type call struct {
	done chan struct{}
	q    Quote
	err  error
}

// group makes concurrent calls for the same cart share one call of fn.
type group struct {
	mu    sync.Mutex
	calls map[string]*call // the calls in flight, by cart
}

// do returns the result of the call of fn in flight for cart, starting one
// if there's none, or ctx.Err() if ctx is done first.
func (g *group) do(ctx context.Context, cart string, fn func() (Quote, error)) (Quote, error) {
	g.mu.Lock()
	c, ok := g.calls[cart]
	if !ok {
		if g.calls == nil {
			g.calls = map[string]*call{}
		}
		c = &call{done: make(chan struct{})}
		g.calls[cart] = c
		// The call belongs to no caller, so it runs in a goroutine of its
		// own: whoever started it can leave as freely as any other caller.
		go func() {
			c.q, c.err = fn()
			g.mu.Lock()
			delete(g.calls, cart)
			g.mu.Unlock()
			close(c.done)
		}()
	}
	g.mu.Unlock()

	select {
	case <-c.done:
		return c.q, c.err
	case <-ctx.Done():
		return Quote{}, ctx.Err()
	}
}
