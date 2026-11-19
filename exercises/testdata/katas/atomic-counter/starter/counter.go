// Package counter is a counter that is safe for concurrent use.
package counter

// Counter counts. Its zero value is ready to use, starting at 0. It is
// safe for concurrent use.
type Counter struct {
}

// Inc adds 1 to the count.
func (c *Counter) Inc() {
}

// Add adds n, which may be negative, to the count.
func (c *Counter) Add(n int64) {
}

// Value returns the current count.
func (c *Counter) Value() int64 {
	return 0
}
