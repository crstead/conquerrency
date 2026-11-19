// Package counter is a counter that's safe to use from many goroutines.
package counter

// Counter counts. Its zero value is ready to use; it must not be copied
// after first use.
type Counter struct {
}

// Inc adds one to the count.
func (c *Counter) Inc() {
}

// Value returns the current count.
func (c *Counter) Value() int {
	return 0
}
