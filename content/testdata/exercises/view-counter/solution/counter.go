package views

import "sync/atomic"

// Counter counts page views. Every method is safe to call from any number
// of goroutines at the same time, and no view is ever lost.
type Counter struct {
	// c.n++ is a load, an add and a store: two goroutines can load the same
	// value and both store value+1, losing a view. An atomic add does all
	// three as one indivisible step. (A sync.Mutex held in both Inc and
	// Value works too.)
	n atomic.Int64
}

// Inc records one view.
func (c *Counter) Inc() {
	c.n.Add(1)
}

// Value returns the number of views recorded so far.
func (c *Counter) Value() int64 {
	// The read must be atomic too: a plain read of a value other
	// goroutines are writing is still a data race.
	return c.n.Load()
}
