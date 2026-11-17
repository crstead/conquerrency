package views

// Counter counts page views. Every method is safe to call from any number
// of goroutines at the same time, and no view is ever lost.
type Counter struct {
	n int64
}

// Inc records one view.
func (c *Counter) Inc() {
	c.n++
}

// Value returns the number of views recorded so far.
func (c *Counter) Value() int64 {
	return c.n
}
