// Package counter is a counter that is safe for concurrent use.
package counter

import "sync/atomic"

// Counter counts. Its zero value is ready to use, starting at 0. It is
// safe for concurrent use.
type Counter struct {
	n atomic.Int64
}

// Inc adds 1 to the count.
func (c *Counter) Inc() {
	c.n.Add(1)
}

// Add adds n, which may be negative, to the count.
func (c *Counter) Add(n int64) {
	c.n.Add(n)
}

// Value returns the current count.
func (c *Counter) Value() int64 {
	return c.n.Load()
}
