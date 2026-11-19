package views

import "sync"

// Inc is correct, but Value reads n without the lock while Inc writes it.
type Counter struct {
	mu sync.Mutex
	n  int64
}

func (c *Counter) Inc() {
	c.mu.Lock()
	c.n++
	c.mu.Unlock()
}

func (c *Counter) Value() int64 {
	return c.n
}
