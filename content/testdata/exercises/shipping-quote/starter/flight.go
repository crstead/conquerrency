package shipping

import "sync"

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

// do calls fn and returns its result, unless a call for cart is already in
// flight; then it waits for that call and returns its result instead.
func (g *group) do(cart string, fn func() (Quote, error)) (Quote, error) {
	g.mu.Lock()
	if c, ok := g.calls[cart]; ok {
		g.mu.Unlock()
		<-c.done
		return c.q, c.err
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
