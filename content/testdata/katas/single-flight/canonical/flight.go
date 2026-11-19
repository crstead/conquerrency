// Package flight makes concurrent calls for the same key share one call.
package flight

import "sync"

// call is one in-flight call of fn; val and err are set before done closes.
type call[V any] struct {
	done chan struct{}
	val  V
	err  error
}

// Group shares calls by key. The zero Group is ready to use.
type Group[K comparable, V any] struct {
	mu    sync.Mutex
	calls map[K]*call[V]
}

// Do calls fn and returns its results, unless a call for key is already in
// flight; then it waits for that call and returns its results instead.
func (g *Group[K, V]) Do(key K, fn func() (V, error)) (V, error) {
	g.mu.Lock()
	if c, ok := g.calls[key]; ok {
		g.mu.Unlock()
		<-c.done
		return c.val, c.err
	}
	if g.calls == nil {
		g.calls = map[K]*call[V]{}
	}
	c := &call[V]{done: make(chan struct{})}
	g.calls[key] = c
	g.mu.Unlock()

	c.val, c.err = fn()

	g.mu.Lock()
	delete(g.calls, key)
	g.mu.Unlock()
	close(c.done)
	return c.val, c.err
}
